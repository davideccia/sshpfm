<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/dist/lockup/final-horizontal-mono-a3e635.svg">
    <img src="brand/dist/lockup/final-horizontal-mono-4d7c0f.svg" alt="sshpfm" width="360">
  </picture>
</p>

<p align="center">
  <strong>Your SSH port forwards, one click away.</strong><br>
  A desktop app for saving SSH local port forwards and turning them on and off, grouped by tag.
</p>

<p align="center">
  <a href="https://github.com/davideccia/sshpfm/releases/latest"><img src="https://img.shields.io/github/v/release/davideccia/sshpfm?color=a3e635&labelColor=1c1c20" alt="Latest release"></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-a3e635?labelColor=1c1c20" alt="Platforms">
  <img src="https://img.shields.io/badge/built%20with-Wails%20v3-a3e635?labelColor=1c1c20" alt="Built with Wails v3">
</p>

<p align="center">
  <a href="#features">Features</a> ·
  <a href="#install">Install</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#development">Development</a>
</p>

<p align="center">
  <img src="docs/screenshots/board.png" alt="The sshpfm board: connections grouped by tag, some tunnels active" width="100%">
</p>

`sshpfm` keeps your `ssh -L` commands as saved **connections** and lays them out as cards on a board, grouped by the **tags** you give them. Start a tunnel, open it in the browser, read its log, stop it: no terminal to keep open and no command to remember. Keys come from the [1Password SSH agent](https://developer.1password.com/docs/ssh/agent/) or your regular `ssh-agent`; a password, when a server needs one, is encrypted at rest behind a master password.

> [!NOTE]
> sshpfm does one thing: **local** port forwarding (`localhost:<local> → <host>:<remote>`). It is not a terminal or a general-purpose SSH client.

## Features

- **A board, not a list.** Every connection is a card with its live state, port mapping and stream count. Cards are grouped by their exact set of tags, so each connection appears once: one group per tag, then tag combinations (`Production + Databases`), then the untagged ones.
- **Coloured tags.** Create, rename, recolour and delete tags right from a group header, or type a new one in the connection form: it is created only when you save. Each group ends with a "New connection" card that comes with the group's tags already filled in.
- **Instant search.** Filter by label, host, username or tag name; groups left with no match disappear.
- **One-click tunnels.** Start and stop each forward, see it go from *connecting* to *active*, count its open streams, and open `http://localhost:<port>` in your browser once it's up.
- **Live logs.** Every tunnel has a log (connect, authentication, streams, keepalive, errors). It opens by itself when something fails.
- **1Password or ssh-agent.** Signs with the first agent it finds: `SSHPFM_AGENT_SOCK`, then 1Password, then `SSH_AUTH_SOCK`. A saved password is offered as a fallback, also for `keyboard-interactive` servers.
- **Encrypted passwords.** A master password unlocks the app at every launch and derives (Argon2id) the key that seals each saved password with AES-256-GCM. Secrets never leave the Go side.
- **Trust on first use.** An unknown or changed host key stops the tunnel and shows you its fingerprint before anything is written to `known_hosts`.
- **Import and export.** Move your connections and their tags between machines as a JSON file (passwords are never included).

## Screenshots

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/tunnel-logs.png" alt="Search filtering the board, with a tunnel's live log open"></td>
    <td width="50%"><img src="docs/screenshots/host-key.png" alt="Trust-on-first-use prompt for an unknown host key"></td>
  </tr>
  <tr>
    <td align="center"><sub>Search and live tunnel log</sub></td>
    <td align="center"><sub>Confirming an unknown host key</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/edit-connection.png" alt="Editing a connection, with its tags and saved password"></td>
    <td width="50%"><img src="docs/screenshots/unlock.png" alt="Master password prompt at launch"></td>
  </tr>
  <tr>
    <td align="center"><sub>Editing a connection and its tags</sub></td>
    <td align="center"><sub>Unlocking with the master password</sub></td>
  </tr>
</table>

## Install

Download the package for your system from the [latest release](https://github.com/davideccia/sshpfm/releases/latest):

| Platform | Package |
| --- | --- |
| macOS (Apple Silicon and Intel) | `sshpfm-<version>.dmg` |
| Windows (x64) | `sshpfm-amd64-installer.exe` |
| Linux (x64) | `sshpfm-linux-amd64.tar.gz` |

> [!IMPORTANT]
> The macOS app is ad-hoc signed, not notarized. On first launch, right-click the app and choose **Open**, then confirm.

On first launch you choose a **master password**. You'll be asked for it at every start.

> [!CAUTION]
> The master password cannot be recovered. If you lose it, "Forgot your master password?" resets the vault: your connections and tags are kept, the saved SSH passwords are deleted.

## How it works

A connection is the saved form of a single forward:

```bash
ssh -N -L <local port>:localhost:<remote bind port> <username>@<host> -p <ssh port>
```

When you start it, sshpfm opens the SSH session in Go (`golang.org/x/crypto/ssh`), listens on `127.0.0.1:<local port>` and pipes each incoming connection through the session, with a keepalive to notice when it drops. Nothing is run through the `ssh` binary, and the frontend never touches the network, the filesystem or your keys: everything goes through the Go service.

Data lives in a local SQLite database:

| Build | Database |
| --- | --- |
| Release | `<user config dir>/sshpfm/sshpfm.db` (e.g. `~/Library/Application Support/sshpfm/` on macOS) |
| Development | `.data/sshpfm.db` in the repository (gitignored), so `make dev` never touches the installed app's data |

> [!TIP]
> To use a specific agent, start the app with `SSHPFM_AGENT_SOCK=/path/to/agent.sock`. It is checked before 1Password and `SSH_AUTH_SOCK`.

## Development

### Prerequisites

- [Go](https://go.dev) 1.26+
- [Node.js](https://nodejs.org) 20.19+ or 22.12+, with npm
- Wails CLI v3, on the same version as the Go module:
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
  ```
  It bundles [Task](https://taskfile.dev), which runs the build.

### Run and build

```bash
make dev             # Vite on 127.0.0.1:9245 with hot reload, Go rebuild and relaunch on change
make check           # go vet, go test, vue-tsc and a frontend build
make build           # macOS universal .app (arm64 + x86_64) in build/bin
make dmg             # package the .app as build/bin/sshpfm-<version>.dmg
make build-windows   # windows/amd64 and the NSIS installer
make build-linux     # linux/amd64 (through Docker on a non-Linux host: run `wails3 task setup:docker` once)
```

`make help` lists every target. After changing a bound Go method, a model or an event, run `make bindings` to regenerate `frontend/bindings/` (never edit it by hand).

### Project layout

```
sshpfm/
├── main.go, app.go        # Wails app and window; the App service whose methods are the bindings
├── store/                 # SQLite persistence: connections, tags, vault, migrations
├── internal/
│   ├── sshauth/           # agent discovery, known_hosts and host-key errors
│   ├── tunnel/            # tunnel manager: dial, listen, pipe, keepalive, status and logs
│   └── vault/             # Argon2id key derivation, AES-256-GCM sealing
├── frontend/src/          # Vue 3 + TypeScript + Tailwind CSS v4 (board, cards, drawer, composables)
├── brand/                 # "Condotto S" logo kit and guidelines
├── tools/appicon/         # renders the app icon onto the macOS grid (`make appicon`)
└── build/                 # Wails config and per-platform packaging
```

[`AGENTS.md`](AGENTS.md) covers the architecture and design rules in depth, and [`CONTEXT.md`](CONTEXT.md) defines the domain vocabulary (Connection, Tunnel, Tag, Group, Search).

### Releases

Pushing a `chore(release): <version>` commit to `main` tags it, creates the GitHub release, and builds and attaches the macOS, Windows and Linux packages. The version comes from [`build/config.yml`](build/config.yml).

## Built with

- **Backend:** Go, [Wails v3](https://v3.wails.io), [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no cgo), `golang.org/x/crypto`
- **Frontend:** Vue 3, TypeScript, Tailwind CSS v4, [Phosphor Icons](https://phosphoricons.com), the [Lilex](https://github.com/mishamyrt/Lilex) typeface (bundled: the app works fully offline)
