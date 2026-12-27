package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"sshpfm/internal/tunnel"
)

//go:embed all:frontend/dist
var assets embed.FS

// icon is used for the About panel and as the Linux window icon; the bundle
// icons themselves are generated from build/appicon.png by the build tasks.
//
//go:embed build/appicon.png
var icon []byte

// appID namespaces the single-instance lock. It matches CFBundleIdentifier
// in build/darwin/Info.plist and productIdentifier in build/config.yml.
const appID = "com.davideccia.sshpfm"

// canvas matches --color-canvas in frontend/src/style.css, so the native
// window does not flash a different shade before the webview paints.
var canvas = application.NewRGB(0x1c, 0x1c, 0x20)

func init() {
	// Registered so the binding generator emits typed payloads for these
	// events, and the frontend's Events.On callbacks are checked against them.
	application.RegisterEvent[tunnel.Status](statusEvent)
	application.RegisterEvent[TunnelLogEvent](logEvent)
}

func main() {
	svc := NewApp()

	app := application.New(application.Options{
		Name: "sshpfm",
		// Shown as the body of the About panel.
		Description: "SSH port-forwarding manager\n\nCopyright © 2026 davideccia",
		Icon:        icon,
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		// A second instance would open the same SQLite file and race for the
		// same local ports, so it hands over to the running window instead.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               appID,
			OnSecondInstanceLaunch: svc.onSecondInstance,
		},
		Mac: application.MacOptions{
			// One window, so closing it is quitting, which also tears the
			// tunnels down instead of leaving them running headless.
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			ProgramName: "sshpfm",
		},
	})
	svc.app = app

	svc.window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "sshpfm",
		Width:  1024,
		Height: 768,
		// Two 300px card columns no longer fit below this; one column
		// with the top bar wrapping still reads fine down to here.
		MinWidth:         640,
		MinHeight:        560,
		BackgroundColour: canvas,
		URL:              "/",
		// The UI has no drop targets; leaving file drop off keeps a stray
		// drag from making the webview navigate away from the app.
		EnableFileDrop: false,
		// Pinch/ctrl-wheel zoom would scale the card grid and the drawer
		// past the minimum window size they are laid out for.
		ZoomControlEnabled: false,
		Mac: application.MacWindow{
			// The frontend declares `color-scheme: dark` unconditionally, so
			// the native chrome is pinned to dark rather than following the
			// system and clashing with it.
			Appearance: application.NSAppearanceNameDarkAqua,
		},
		Windows: application.WindowsWindow{
			Theme: application.Dark,
		},
		Linux: application.LinuxWindow{
			Icon: icon,
			// WebKitGTK acceleration is unreliable on VMs.
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})

	if err := app.Run(); err != nil {
		log.Fatalf("sshpfm: %v", err)
	}
}
