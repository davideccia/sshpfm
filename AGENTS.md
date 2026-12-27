# AGENTS.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`sshpfm` — a Wails v3 (Go + Vue/TypeScript) desktop app for configuring and managing SSH local port forwards, using the 1Password SSH agent for key authentication when available and falling back to a standard `ssh-agent`.

## Commands

Prefer the `Makefile` targets; they wrap the `wails3 task` targets in `Taskfile.yml` and `build/*/Taskfile.yml` and carry the flags the raw commands need. The CLI is `wails3` (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`, kept on the same version as the `github.com/wailsapp/wails/v3` module and the `@wailsio/runtime` npm package).

- `make dev` — live development (`wails3 dev -config build/config.yml`: Vite on `127.0.0.1:9245`, Go rebuild and relaunch on change)
- `make check` — `go vet ./...`, `go test ./...`, and the frontend type-check and build (`vue-tsc --noEmit && vite build`)
- `make bindings` — regenerate `frontend/bindings/` after changing a bound method, a model, or a registered event
- `make build` — macOS universal `.app` (arm64 + x86_64) into `build/bin`, ad-hoc codesigned by the darwin Taskfile
- `make build-mac-arm64` / `make build-mac-amd64` — single-arch macOS builds
- `make build-windows` — windows/amd64 with the NSIS installer; `make build-linux` — linux/amd64 (through Docker on a non-Linux host: `wails3 task setup:docker` once)
- `make dmg` — package the macOS `.app` as `build/bin/sshpfm-<version>.dmg`
- `make appicon` — regenerate `build/appicon.png` from `brand/logo-icon.png`
- `make clean` — drop `build/bin` and `frontend/dist`

TypeScript is held on 6.x (`~6.0.3`): `vue-tsc` 3.4 loads `typescript/lib/tsc`, which the native TypeScript 7 package no longer exports. Lift the pin once `vue-tsc` supports 7.

## Build configuration

| What                                   | Where                                                                                             |
| -------------------------------------- | ------------------------------------------------------------------------------------------------- |
| App name, version, copyright, comments | `build/config.yml` (`info` block) — `wails3 task common:update:build-assets` regenerates the plists, `build/windows/info.json`, NSIS and nfpm files from it |
| macOS bundle metadata                  | `build/darwin/Info.plist`, `Info.dev.plist` (bundle ID `com.davideccia.sshpfm`, min system 12.0) |
| Windows metadata and installer         | `build/windows/` (`info.json`, `nsis/`, `msix/`)                                                  |
| Linux packaging                        | `build/linux/` (`nfpm/`, `desktop`, `appimage/`)                                                  |
| App icon                               | `build/appicon.png` — `common:generate:icons` derives `darwin/icons.icns`, `windows/icon.ico` and `linux/icons/` from it |
| Window size, theme, per-OS options     | `main.go`                                                                                         |

`update:build-assets` overwrites the generated files: after running it, restore the keys added by hand to the macOS plists (`CFBundleDisplayName`, `LSApplicationCategoryType`, `NSSupportsAutomaticGraphicsSwitching`).

`brand/` holds the logo kit (masters, `dist/` variants and web icons, `GUIDELINES.md`, presentation and archives); nothing in the build reads it except `make appicon`, which takes `brand/logo-icon.png` (rendered from `brand/logo-icon.svg`). `tools/appicon` renders the icon onto Apple's macOS grid (an 824×824 rounded square inside a 1024×1024 transparent canvas); run it through `make appicon` after changing the brand mark.

The macOS bundle is ad-hoc signed, not notarized: it runs locally with a stable identity, but a copy moved to another Mac needs right-click → Open or a Developer ID signature.

## Architecture

`App` (`app.go`) is the one Wails v3 service: `main.go` registers it with `application.NewService`, then hands it the `*application.App` and the main `*application.WebviewWindow` before `Run`, which is how it emits events (`app.Event.Emit`), opens dialogs (`app.Dialog`) and the browser (`app.Browser`). `ServiceStartup` stores the service context and runs `init`; `ServiceShutdown` stops the tunnels and closes the store. Its exported methods are the bindings, generated with the models and the typed events (`application.RegisterEvent` in `main.go`'s `init`) into `frontend/bindings/` — do not hand-edit that directory; `make bindings`, `wails3 dev` and the build tasks regenerate it. Slices come back as `T[] | null` and pointers as `T | null`, so the composables default nil slices with `?? []`.

Go side:

- `store/` — SQLite (`modernc.org/sqlite`, pure Go, no cgo) persistence of `Connection` profiles at `<user config dir>/sshpfm/sshpfm.db` in release builds (`-tags production`, `datadir_production.go`) and at `.data/sshpfm.db` in the repository (gitignored, `datadir_dev.go`) in every other build, so `make dev` never touches the installed app's data. Schema changes go through the `migrations` ladder tracked by `PRAGMA user_version`: append a step, never edit one that has shipped
- `internal/sshauth/` — agent discovery (`FindAgent` checks `SSHPFM_AGENT_SOCK`, then the 1Password socket, and `SSH_AUTH_SOCK` last, because on macOS it points at the launchd agent even when 1Password is installed) and `known_hosts` handling, including the typed `UnknownHostKeyError`/`ChangedHostKeyError` that drive the trust-on-first-use dialog
- `internal/vault/` — Argon2id key derivation and AES-256-GCM sealing, with no knowledge of connections or SQL
- `internal/tunnel/` — `Manager` owns one `tunnel` per connection id: dial, listen locally, pipe streams, keepalive, and push `Status` changes out through the callback `app.go` wires to the `tunnel:status` Wails event. `authMethods` offers the agent key first and the profile's stored password second (as both `password` and `keyboard-interactive`, since PAM servers advertise only the latter); a missing agent is fatal only when there is no password to fall back on

### Tags

A Tag (`id`, `label`, `color`) is attached to Connections many-to-many through `connection_tags`; both foreign keys cascade, so deleting a Tag only unlinks it and deleting a Connection never deletes a Tag. Labels are unique case-insensitively (`COLLATE NOCASE`, at most 24 characters), colours are free `#rrggbb`. The domain vocabulary lives in `CONTEXT.md`.

- **A Connection's Tags are always replaced, never merged.** `Tags` is read-only; on Create/Update the store sets the full set from `TagIDs` plus `NewTags`, in the same transaction as the profile. `NewTags` are matched by label and created only if missing, which is what lets the form hold a typed Tag until Save, so cancelling leaves nothing behind. Import uses the same path to match exported Tags by label.
- **Assigning Tags is a Connection edit**, so it is refused while the tunnel is up. Adding, renaming, recolouring and deleting a Tag (`CreateTag`/`UpdateTag`/`DeleteTag`, from the board's `TagEditor` and group headers) are not, since no tunnel depends on them.
- **The board groups Connections by their exact Tag set** (`lib/groups.ts`), so each Connection appears once: single-Tag groups in label order, then combinations by size and label, then "Untagged" (only when non-empty). Every Tag always has its single group, even empty, because its header is the only place the Tag is renamed, recoloured or deleted; combination headers show chips only. Each group ends with a "New connection" card that opens the form with that group's Tags prefilled. The search (label, host, username, Tag label) is in memory and hides groups left with no match.

### Password storage

Optional per-connection SSH passwords are encrypted at rest. `vault.Derive` stretches the master password into 64 bytes: the first half is the AES key and never leaves memory, the second is the verifier stored in the `vault` table. The master password is asked for at every launch and gates the whole UI; losing it is unrecoverable by design, and `ResetVault` clears the vault and every `password_enc` while keeping the profiles.

Three rules hold this together:

- **The store owns the crypto.** `Store.Unlock` installs the key, and seal/open happen inside `store/`. No caller can write a plaintext password to SQL by accident.
- **`Password` is write-only, `HasPassword` is read-only.** `ListConnections` runs every profile through `Redacted()`, so no secret crosses the Wails bridge. `StartTunnel` is the one consumer of the decrypted value.
- **A nil `Password` on update means "leave it alone".** An empty string removes it. That is what lets the edit form show a blank password field without wiping the secret: the form sends `null`, which decodes to the nil pointer.

`app.go` records a startup failure in `initErr` instead of returning it from `ServiceStartup` (which would abort `Run` before the window opens), so the window still opens and every binding fails with a readable message (`ready()`). Bindings that touch connection data use `unlocked()`, which adds the vault check on top. It also refuses edits to a connection whose tunnel is up, and refuses to open a browser at a tunnel that is down.

Frontend (`frontend/src`): `App.vue` renders `VaultGate` until `useVault` reports `unlocked`, then `ConnectionBoard` (top bar with search, a `TagGroup` per group, a `ConnectionCard` per Connection with its start/stop, browser, log and host-key prompt) and, when open, the right-hand `Drawer` holding either `ConnectionPanel` (create, edit, delete) or `SettingsPanel`. App owns what the drawer shows; overlays share keyboard handling through `useModalFocus`, whose stack lets a `Dialog` (z-50) open over the `Drawer` (z-40) without one Escape closing both. `composables/` wrap the generated bindings (`useConnections`, `useTags`, `useTunnels` and `useTunnelLogs` — which subscribe to `tunnel:status` and `tunnel:log` through `Events.On` from `@wailsio/runtime`, whose callback receives the event and reads the payload from `.data` — and `useVault`), `components/ui/` holds the primitives. No direct filesystem/network/SSH access from the frontend.

### Styling

Tailwind CSS v4 (via `@tailwindcss/vite`), utility classes in the template. Do not add component `<style>` blocks, CSS modules, or a UI library — there are none in the codebase, and a second styling system would fork the palette.

The design tokens live in one `@theme` block in `frontend/src/style.css` and generate the utilities the components use: the `bg-canvas`/`bg-hover` surfaces, text (`text-ink`, `text-ink-muted`, `text-ink-faint`), the lime accent, `danger`, and the per-state tunnel colours. Reach for a token before a raw Tailwind palette class (`bg-neutral-900`) or an arbitrary value — the exceptions are one-off geometry like `w-[300px]`.

**The UI is neumorphic (dark neumorphism).** Elevation comes entirely from a dual box-shadow — a dark shadow and a light highlight, faking a light source — on an element filled with the _same_ background as its parent, not from the old border+lighter-surface-swap approach. That is why `border-line`/`border-line-strong`/`bg-surface`/`bg-raised` no longer exist as tokens: a bordered, differently-shaded panel reads as flat, not embossed. Live shadow tokens, all in `style.css`:

- `shadow-neu-out` / `shadow-neu-out-sm` — convex, resting state (buttons, dialogs, cards).
- `shadow-neu-in` / `shadow-neu-in-sm` — concave, for recessed elements (inputs, pressed buttons, the "New connection" card, inline data chips).
- `shadow-neu-bar-edge` — a bottom-only groove that separates a same-colour band (the top bar, the drawer header) from the content below without a hard line.

`--color-canvas` sits at `#1c1c20` rather than near-black on purpose: both the black shadow and the white highlight need visible headroom to blend into, which a background already close to pure black does not give them. A border survives only as a semantic signal, never a structural one — e.g. `border-danger` on a validation or alert message.

Four rules the tokens encode, all load-bearing:

- **Dark only.** `style.css` declares `color-scheme: dark` unconditionally, there is no light palette and no `dark:` variant anywhere. That is also why `main.go` pins the native chrome to dark (`NSAppearanceNameDarkAqua`, `application.Dark`) and sets the window background to `--color-canvas`, and why the neumorphic shadow pair uses tinted-black/tinted-white rather than the light-grey base a typical neumorphism reference palette assumes.
- **Accent contrast.** `accent` is the lime brand hue (`#a3e635`). Lime is a light accent, so text on a lime fill is `text-canvas`, never white (1.5:1): filled buttons rest on `accent-strong` with `text-canvas` and brighten to `accent` on hover, lime text uses `accent-ink`. `danger` is a dark fill and keeps white text.
- **One accent.** Lime only, except the semantic `state-*` colours for tunnel status and user-chosen Tag colours, which appear only as a swatch dot (`TagChip`), never behind text. The suggested Tag swatches are data in `src/lib/tags.ts`, not tokens.
- **Shape consistency.** Panels/dialogs use `rounded-2xl`, buttons/inputs use `rounded-xl`, inline data chips use `rounded-lg` — pick the radius by element category, not per component.

Icons come from `@phosphor-icons/vue`. The font is Lilex (a monospace face, used for both `--font-sans` and `--font-mono`, so all UI text is one family), self-hosted through `@fontsource-variable/lilex`. There is no display face: the logo (symbol and monoline wordmark) is inline SVG in `currentColor` in `components/BrandLogo.vue`, copied from the masters in `brand/` — never retype the wordmark in a font. The app must render with no network.
