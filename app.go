package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"sshpfm/internal/sshauth"
	"sshpfm/internal/tunnel"
	"sshpfm/store"
)

// statusEvent is the frontend event carrying tunnel state changes.
const statusEvent = "tunnel:status"

// logEvent is the frontend event carrying tunnel activity log lines.
const logEvent = "tunnel:log"

// jsonFilter limits the export and import dialogs to JSON files.
var jsonFilter = []application.FileFilter{
	{DisplayName: "JSON (*.json)", Pattern: "*.json"},
}

// TunnelLogEvent is the payload emitted on logEvent.
type TunnelLogEvent struct {
	ID  int64          `json:"id"`
	Log tunnel.LogLine `json:"log"`
}

// App is the Wails service bound to the frontend: every exported method is a
// binding, generated into frontend/bindings/sshpfm/app.ts.
type App struct {
	// ctx is the service context Wails hands to ServiceStartup. It lives as
	// long as the application and is cancelled right before shutdown.
	ctx context.Context
	// app and window are set by main before Run, and used for events,
	// dialogs and bringing the window back to the front.
	app    *application.App
	window *application.WebviewWindow

	store   *store.Store
	tunnels *tunnel.Manager

	// initErr records a startup failure instead of killing the process,
	// so the window still opens and can explain what went wrong.
	initErr error
}

// NewApp creates the App service. main wires app and window into it before
// the application runs.
func NewApp() *App {
	return &App{}
}

// ServiceStartup is called by Wails when the application starts. A failure
// is recorded rather than returned: returning it would abort Run before the
// window opens, and the window is where the user can read what went wrong.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.ctx = ctx

	if err := a.init(); err != nil {
		a.initErr = err
		log.Printf("sshpfm: startup failed: %v", err)
	}
	return nil
}

func (a *App) init() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("resolve user config dir: %w", err)
	}

	appDir := filepath.Join(configDir, "sshpfm")
	if err := os.MkdirAll(appDir, 0o700); err != nil {
		return fmt.Errorf("create app config dir: %w", err)
	}

	s, err := store.Open(filepath.Join(appDir, "sshpfm.db"))
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	a.store = s

	knownHosts, err := sshauth.DefaultKnownHosts()
	if err != nil {
		return err
	}
	a.tunnels = tunnel.NewManager(knownHosts,
		func(s tunnel.Status) {
			a.app.Event.Emit(statusEvent, s)
		},
		func(id int64, l tunnel.LogLine) {
			a.app.Event.Emit(logEvent, TunnelLogEvent{ID: id, Log: l})
		},
	)

	if ag, err := sshauth.FindAgent(); err != nil {
		// Not fatal: the user may start the agent later. It only bites
		// when they try to connect.
		log.Printf("sshpfm: no ssh agent yet: %v", err)
	} else {
		log.Printf("sshpfm: using %s agent at %s", ag.Source, ag.Path)
	}

	return nil
}

// onSecondInstance runs when the user launches sshpfm while it is already
// running. The second process exits on its own; all this has to do is bring
// the existing window back to the front.
func (a *App) onSecondInstance(application.SecondInstanceData) {
	if a.window == nil {
		return
	}
	a.window.UnMinimise()
	a.window.Show()
	a.window.Focus()
}

// ServiceShutdown is called by Wails when the application exits. It closes
// every tunnel and the database.
func (a *App) ServiceShutdown() error {
	if a.tunnels != nil {
		a.tunnels.StopAll()
	}
	if a.store != nil {
		// With the tunnels down, drop the master key before closing the
		// database, so it does not sit in memory through the rest of the
		// teardown.
		a.store.Lock()
		if err := a.store.Close(); err != nil {
			return fmt.Errorf("close store: %w", err)
		}
	}
	return nil
}

// ready reports the startup failure, if any, so every binding fails with
// a clear message rather than a nil-pointer panic.
func (a *App) ready() error {
	if a.initErr != nil {
		return fmt.Errorf("sshpfm could not start: %w", a.initErr)
	}
	return nil
}

// StartupError returns the startup failure message, or "" when the app
// initialised cleanly.
func (a *App) StartupError() string {
	if a.initErr == nil {
		return ""
	}
	return a.initErr.Error()
}

// ListConnections returns all stored SSH port-forwarding profiles.
func (a *App) ListConnections() ([]store.Connection, error) {
	if err := a.unlocked(); err != nil {
		return nil, err
	}
	conns, err := a.store.List(a.ctx)
	if err != nil {
		return nil, err
	}
	// Stored passwords have no use in the frontend, and shipping them
	// across the bridge would park every secret in the renderer.
	for i, c := range conns {
		conns[i] = c.Redacted()
	}
	return conns, nil
}

// CreateConnection validates and persists a new connection profile.
func (a *App) CreateConnection(c store.Connection) (int64, error) {
	if err := a.unlocked(); err != nil {
		return 0, err
	}
	return a.store.Create(a.ctx, c)
}

// UpdateConnection persists changes to an existing connection profile.
// Editing a profile whose tunnel is up is refused: the running forward
// would keep using the old settings, which is worse than saying no.
func (a *App) UpdateConnection(c store.Connection) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	if a.tunnels.IsRunning(c.ID) {
		return errors.New("stop the tunnel before editing this connection")
	}
	return a.store.Update(a.ctx, c)
}

// ListTags returns every Tag with how many Connections carry it.
func (a *App) ListTags() ([]store.Tag, error) {
	if err := a.unlocked(); err != nil {
		return nil, err
	}
	return a.store.ListTags(a.ctx)
}

// CreateTag adds a Tag from the Tags view, before any Connection uses it.
func (a *App) CreateTag(t store.Tag) (int64, error) {
	if err := a.unlocked(); err != nil {
		return 0, err
	}
	return a.store.CreateTag(a.ctx, t)
}

// UpdateTag renames or recolours a Tag. Unlike UpdateConnection it is
// allowed while tunnels are up: a Tag is not part of any tunnel's settings,
// and refusing would make a Tag on an always-on tunnel impossible to rename.
func (a *App) UpdateTag(t store.Tag) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	return a.store.UpdateTag(a.ctx, t)
}

// DeleteTag removes a Tag from every Connection that carries it. Allowed
// while tunnels are up, for the same reason as UpdateTag.
func (a *App) DeleteTag(id int64) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	return a.store.DeleteTag(a.ctx, id)
}

// DeleteConnection removes a connection profile by id, stopping its
// tunnel first.
func (a *App) DeleteConnection(id int64) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	if err := a.tunnels.Stop(id); err != nil {
		return err
	}
	return a.store.Delete(a.ctx, id)
}

// StartTunnel opens the local port forward for the given connection.
func (a *App) StartTunnel(id int64) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	c, err := a.store.Get(a.ctx, id)
	if err != nil {
		return err
	}
	return a.tunnels.Start(a.ctx, c)
}

// StopTunnel closes the local port forward for the given connection.
func (a *App) StopTunnel(id int64) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	return a.tunnels.Stop(id)
}

// TunnelStatuses returns the current state of every tracked tunnel.
func (a *App) TunnelStatuses() ([]tunnel.Status, error) {
	if err := a.unlocked(); err != nil {
		return nil, err
	}
	return a.tunnels.Statuses(), nil
}

// ConnectionLogs returns the in-memory activity log for one connection's
// tunnel, oldest first. Empty (not nil) when the tunnel has never run.
func (a *App) ConnectionLogs(id int64) ([]tunnel.LogLine, error) {
	if err := a.unlocked(); err != nil {
		return nil, err
	}
	if logs := a.tunnels.Logs(id); logs != nil {
		return logs, nil
	}
	return []tunnel.LogLine{}, nil
}

// OpenInBrowser opens the local end of a running tunnel in the user's
// default browser. It refuses when the tunnel is down, because the
// browser would only show a connection-refused page.
func (a *App) OpenInBrowser(id int64) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	if !a.tunnels.IsRunning(id) {
		return errors.New("start the tunnel before opening it in the browser")
	}
	c, err := a.store.Get(a.ctx, id)
	if err != nil {
		return err
	}

	// http, not https: a forward terminates at a plain local socket, and
	// the overwhelming majority of forwarded services speak http there.
	url := fmt.Sprintf("http://localhost:%d", c.LocalPort)
	if err := a.app.Browser.OpenURL(url); err != nil {
		return fmt.Errorf("open in browser: %w", err)
	}
	return nil
}

// ExportDatabase lets the user save every connection, minus their
// passwords, to a JSON file of their choosing. An empty path means the
// save dialog was cancelled, which is not an error.
func (a *App) ExportDatabase() error {
	if err := a.unlocked(); err != nil {
		return err
	}

	path, err := a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:    "Export sshpfm connections",
		Filename: "sshpfm-export.json",
		Filters:  jsonFilter,
		Window:   a.window,
	}).PromptForSingleSelection()
	if err != nil {
		return fmt.Errorf("export database: %w", err)
	}
	if path == "" {
		return nil
	}

	conns, err := a.store.ExportData(a.ctx)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(conns, "", "  ")
	if err != nil {
		return fmt.Errorf("export database: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("export database: %w", err)
	}
	return nil
}

// ImportDatabase lets the user restore connections from a file exported by
// ExportDatabase. An empty path means the open dialog was cancelled, which
// is not an error.
func (a *App) ImportDatabase() error {
	if err := a.unlocked(); err != nil {
		return err
	}

	path, err := a.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:          "Import sshpfm connections",
		CanChooseFiles: true,
		Filters:        jsonFilter,
		Window:         a.window,
	}).PromptForSingleSelection()
	if err != nil {
		return fmt.Errorf("import database: %w", err)
	}
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("import database: %w", err)
	}
	var conns []store.Connection
	if err := json.Unmarshal(data, &conns); err != nil {
		return fmt.Errorf("import database: invalid file: %w", err)
	}
	return a.store.ImportData(a.ctx, conns)
}

// TrustHostKey records the host key the given tunnel stopped on and
// retries the connection. Call it only after the user has confirmed the
// fingerprint shown in the status.
func (a *App) TrustHostKey(id int64) error {
	if err := a.unlocked(); err != nil {
		return err
	}
	return a.tunnels.TrustHostKey(a.ctx, id)
}
