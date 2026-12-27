<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/final-horizontal.svg">
    <img src="brand/dist/lockup/final-horizontal-mono-4d7c0f.svg" alt="sshpfm" width="360">
  </picture>
</p>

<p align="center">
  A desktop app for configuring and managing SSH local port forwards.
</p>

---

`sshpfm` is a native macOS/Windows/Linux desktop app, built with [Wails](https://wails.io) (Go + Vue 3), for keeping a list of SSH local port-forward profiles and turning them on and off without typing `ssh -L` by hand. It authenticates through the [1Password SSH agent](https://developer.1password.com/docs/ssh/agent/) when available, falling back to a standard `ssh-agent`, and can optionally store a per-connection password, encrypted at rest.

> [!NOTE]
> This is a personal tool built for one workflow — local port forwarding through jump hosts — not a general-purpose SSH client.

## Screenshots

<p align="center">
  <img src="docs/screenshots/unlock.png" alt="Unlock screen" width="49%">
  <img src="docs/screenshots/tunnel-active.png" alt="Active tunnel with live logs" width="49%">
</p>
<p align="center">
  <img src="docs/screenshots/new-connection.png" alt="New connection form" width="49%">
  <img src="docs/screenshots/settings.png" alt="Settings — import/export connections" width="49%">
</p>

## Features

- **Connection profiles** — host, port, credentials, and one or more local→remote port forwards, persisted in a local SQLite database.
- **1Password / ssh-agent authentication** — signs with whichever agent it finds, in that order, with an override via `SSHPFM_AGENT_SOCK`.
- **Optional encrypted passwords** — a master password gates the app and derives the key that seals per-connection passwords with AES-256-GCM; the plaintext never touches disk or crosses into SQL by accident.
- **Trust-on-first-use host keys** — unknown or changed host keys prompt before a tunnel is opened, instead of failing silently or trusting blindly.
- **Live tunnel status and logs** — connect/disconnect from the sidebar, watch state changes and activity lines stream in per connection.
- **Import / export** — back up or move connection profiles between machines from the settings page.

## Getting started

### Prerequisites

- [Go](https://go.dev) 1.26+
- [Node.js](https://nodejs.org) 20.19+ and npm
- Wails CLI v3: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0` (it bundles [Task](https://taskfile.dev), which runs the build)

### Run in development

```bash
make dev
```

This starts `wails3 dev` with `build/config.yml`: a Vite dev server on `127.0.0.1:9245` (override with `WAILS_VITE_PORT`) with hot reload for the frontend, and a Go rebuild and relaunch on change.

### Build

```bash
make build          # macOS universal .app (arm64 + x86_64), ad-hoc signed
make build-windows   # windows/amd64, with NSIS installer
make build-linux     # linux/amd64 (cross-compiles through Docker: run `wails3 task setup:docker` once)
make dmg             # package the macOS .app as a .dmg
```

Build artifacts land in `build/bin`. See the [Makefile](Makefile) for the full target list (`make help`).

> [!IMPORTANT]
> The macOS build is ad-hoc signed, not notarized. It runs fine locally, but a copy moved to another Mac needs right-click → Open, or a Developer ID signature.

### Checks

```bash
make check      # go vet ./..., go test ./..., vue-tsc --noEmit + vite build
make bindings   # regenerate frontend/bindings after changing a bound method or event
```

## Architecture

The `App` struct (`app.go`) is registered as a Wails v3 service: its exported methods become bindings, generated into `frontend/bindings/` together with the typed tunnel events registered in `main.go`. Do not hand-edit them; `make bindings` regenerates them.

```
sshpfm/
├── app.go                 # Wails App service: connections, tunnels, vault
├── main.go                # application/window options, events, embedded assets
├── Taskfile.yml           # wails3 build tasks (per-OS tasks under build/)
├── store/                 # SQLite persistence (modernc.org/sqlite, no cgo)
├── internal/
│   ├── sshauth/           # agent discovery + known_hosts / TOFU handling
│   ├── vault/             # Argon2id key derivation, AES-256-GCM sealing
│   └── tunnel/            # tunnel.Manager: dial, listen, pipe, keepalive, status
└── frontend/
    ├── src/                # Vue 3 app (App.vue, composables/, components/ui/)
    └── bindings/           # generated bindings — do not edit
```

**Password storage.** `vault.Derive` stretches the master password into 64 bytes: the first half is the AES key and stays in memory only, the second is the verifier stored in the `vault` table. The master password is required at every launch and gates the whole UI. `Store.Unlock` installs the key and all sealing/opening happens inside `store/`, so no caller can write a plaintext password to SQL by accident — `Password` is write-only, `HasPassword` is read-only, and every profile returned to the frontend is redacted.

**Agent discovery.** `internal/sshauth.FindAgent` checks `SSHPFM_AGENT_SOCK`, then the 1Password socket, then `SSH_AUTH_SOCK` last — on macOS the latter points at the launchd agent even when 1Password is installed, so it can't be checked first.

## Configuration

| What | Where |
| --- | --- |
| App name, version, copyright | [`build/config.yml`](build/config.yml) (then `wails3 task common:update:build-assets`) |
| Window size, theme, per-OS options | [`main.go`](main.go) |
| macOS bundle metadata | `build/darwin/Info.plist`, `Info.dev.plist` |
| Windows metadata / installer | `build/windows/` (`info.json`, `nsis/`) |
| Linux packaging | `build/linux/` (`nfpm/`, `desktop`) |
| App icon | `build/appicon.png` (regenerate with `make appicon` from `brand/logo-icon.png`; logo kit and guidelines in [`brand/`](brand/README.md)) |
| SQLite database | `<user config dir>/sshpfm/sshpfm.db` |

## Tech stack

- **Backend:** Go, [Wails v3](https://v3.wails.io), [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no cgo), `golang.org/x/crypto` for SSH and Argon2id
- **Frontend:** Vue 3 (Composition API), TypeScript, Tailwind CSS v4, [Phosphor Icons](https://phosphoricons.com)
