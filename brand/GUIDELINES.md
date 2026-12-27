# sshpfm — Logo Guidelines (compact)

## 1. The logo
- **Idea**: the S of *ssh* is a monoline conduit joining two ports — local (bottom-left) and remote (top-right). One continuous stroke = one tunnel; the two detached dots are the ports.
- **Versions**: primary horizontal (`final-horizontal.svg`) · stacked (`final-stacked.svg`) · symbol-only (`final-symbol.svg`) · wordmark-only (`wordmark.svg`).
- **Files**: SVG masters at the folder root; one-colour / square / favicon / app-icon variants and the web icon set in `dist/symbol/` and `dist/lockup/`. Use SVG for screens; raster PNGs are provided at 32/512/1024 (symbol) and 1200 (lockup).

## 2. Clear space
Keep a clear zone of **1 × port-dot diameter** (the filled circle at the end of the S) around the logo on all sides. The zone scales with the logo — never a fixed pixel distance.

## 3. Minimum size
| Version | Screen | Print |
|---|---|---|
| Horizontal | 120 px wide | 32 mm wide |
| Symbol | 16 px (`favicon.svg`) | 6 mm |

**One symbol everywhere**: the same full symbol is used at every size — app icon, web icons and favicon included. At ≤16 px the port gaps close optically on their own; there is no separate small-size cut.

## 4. Colour
| Name | HEX | RGB | CMYK (approx) | Pantone (approx) |
|---|---|---|---|---|
| Accent lime | #a3e635 | 163, 230, 53 | 29, 0, 77, 10 | ≈ 375 C |
| Accent ink (text / light bg) | #4d7c0f | 77, 124, 15 | 38, 0, 88, 51 | ≈ 377 C |
| Canvas ink | #1c1c20 | 28, 28, 32 | 12, 12, 0, 87 | ≈ Black 6 C |

CMYK / Pantone are conversions for reference — proof before print.

**Approved logo/background pairs**: lime on `#1c1c20` · ink `#4d7c0f` on white/light · white on `#1c1c20` (use the thinned `final-symbol-reversed.svg`) · black on white. Lime on light only as a large graphic, never for text or small marks (use ink). On photos or busy areas use the white or black version on a calm zone, or the app-icon tile.

## 5. Typography
- **Wordmark**: custom monoline lowercase `sshpfm` (this kit, `wordmark.svg`). Do not retype it in a font.
- **UI / body**: Lilex (self-hosted, `@fontsource-variable/lilex`, OFL). The old Dited dot-matrix display face is retired for the wordmark.
- The wordmark stroke and round terminals match the symbol's monoline geometry.

## 6. Don'ts
Don't stretch or squash · don't recolour outside the palette · don't rotate · don't add shadows, outlines, gradients or effects · don't rearrange or resize the parts of a lockup · don't re-attach or move the port dots · don't place on busy backgrounds without a container · don't recreate the wordmark by typing it · don't introduce a simplified/fused variant of the symbol (one mark at all sizes).

## 7. Contact / masters
Master files: this folder (`brand/`). Applied to `brand/logo-icon.svg`/`.png`, `build/appicon.png` (via `make appicon`), `frontend/src/components/BrandLogo.vue` and the accent tokens in `frontend/src/style.css`.
