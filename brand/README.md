# sshpfm logo kit — "Condotto S"

Redesign approved direction: **A — Condotto S**. The S of *ssh* is a monoline conduit joining two ports
(local bottom-left, remote top-right). Palette: lime `#a3e635` on `#1c1c20`, with ink `#4d7c0f` for text / light backgrounds. (Previous purple version archived in `archive-purple/`.)

Applied to the repo (see *Applied* below). `archive-arch/` keeps the original arch + chevron mark, its wordmark PNG and the retired Dited display font.

## Masters (root)
| File | Use |
|---|---|
| `final-symbol.svg` | primary symbol (lime) |
| `final-symbol-reversed.svg` | white, thinned, for dark backgrounds |
| `wordmark.svg` | custom monoline lowercase `sshpfm` |
| `final-horizontal.svg` | primary horizontal lockup |
| `final-stacked.svg` | stacked lockup |

Retired: `retired-small-cut/` — a fused-terminal small cut, superseded by using the **full symbol at all sizes** (the fused version erased the port dots and broke consistency).

## Variants & icons
- `dist/symbol/` — black / white / mono lime `#a3e635` / mono ink `#4d7c0f`, square, favicon, app-icon (SVG + PNG 32/512/1024),
  plus the full web set: `favicon.ico`, `favicon-16/32/48.png`, `apple-touch-icon.png`, `icon-192/512.png`,
  `maskable-512.png`, `site.webmanifest`, `head-snippet.html`.
- `dist/lockup/` — horizontal black / white / mono lime / mono ink (SVG + PNG 1200).

## Presentation & docs
- `presentation.html` + `slides/slide-01..05.png` — client board (brief, final design, dev-tool mockups:
  README, app icon, website, terminal, sticker, social).
- `GUIDELINES.md` — compact usage guide (clear space, min sizes, colour, don'ts).
- `kit-overview.html` / `kit-overview.png` — one-image contact sheet of the kit.
- `concepts.png` — the earlier greyscale concept checkpoint (A/B/C).

## Applied
1. `logo-icon.svg` / `logo-icon.png` — the symbol on a full-bleed `#1c1c20` tile, same inset as `dist/symbol/final-symbol-app-icon.svg`.
   `make appicon` turns the PNG into `build/appicon.png`; `wails3 task common:generate:icons` derives the `.icns`, `.ico` and Linux PNGs.
2. UI — `frontend/src/components/BrandLogo.vue` inlines the symbol and wordmark in `currentColor` (horizontal, stacked, symbol, wordmark); the Dited wordmark is retired.
3. UI palette — the accent tokens in `frontend/src/style.css` moved from purple to lime.
4. Frontend favicon — `frontend/public/favicon.svg` + `favicon.ico` from `dist/symbol/`.
