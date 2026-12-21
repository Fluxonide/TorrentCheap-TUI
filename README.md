# TorrentCheap TUI

An unofficial Bubble Tea terminal client for [torrentcheap.com](https://torrentcheap.com).

## Install

**Linux & macOS** (x86-64 / ARM64) — installs the latest release candidate to `~/.local/bin` (override with `INSTALL_DIR`, or replace `rc` with a specific tag like `v1.0.0-rc.2`):

```sh
curl -fsSL https://raw.githubusercontent.com/Fluxonide/TorrentCheap-TUI/main/install.sh | sh -s -- rc
```

**Windows** — download the `.exe` from [GitHub Releases](https://github.com/Fluxonide/TorrentCheap-TUI/releases).

> Linux clipboard support requires `wl-clipboard` (Wayland) or `xclip`/`xsel` (X11).

## Build & Run

```sh
go build -o torrentcheap ./cmd/torrentcheap
./torrentcheap
```

- Set `TC_EMAIL` to prefill your email.
- On Linux, session tokens are stored in the desktop keyring via `secret-tool` (password is never saved).
- Run `./torrentcheap --logout` to clear the saved session.

## Controls

| Key | Action |
| --- | --- |
| `1` / `2` / `Tab` | Switch between **Files** and **Downloads** |
| `H` / `F` | View history or failed downloads (`Esc` returns) |
| `↑` `↓` / `j` `k` | Move selection (`PgUp`/`PgDn`, `g`/`G` to jump) |
| `Enter` / `→` | Open folder or copy file download URL |
| `←` / `Backspace` / `Esc` | Go up, clear filter, or cancel |
| `/` | Live filter |
| `s` | Sort list (saved per view) |
| `o` / `Space` | Open **Actions** menu (or click `⋮`) |
| `a` | Add magnet or HTTP(S) URL |
| `c` / `d` | Copy a single file’s link / download a file or folder ZIP in the browser |
| `n` / `e` / `x` (`Delete`) | New folder / rename / delete or stop |
| `t` / `m` / `?` | Themes (21 presets) / compact mode / help |
| `p` | My account, usage limits, private torrent permissions and app settings |
| `L` | Log out on this device |
| `u` / `r` / `q` | Check updates / refresh / quit |

**Mouse:** click tabs, folders, breadcrumbs, or `⋮` actions; scroll wheel to move; right-click to go back/cancel; hold `Shift` while dragging to select text.

**Updates:** versioned builds check GitHub at startup and every 6 hours, verify SHA-256 checksums, and update in-place via `u`.

## Development

```sh
go test ./...
```

- `cmd/torrentcheap/` — CLI entry point (`--version`, `--logout`)
- `internal/api/` — HTTP client, auth, transfers, and item actions
- `internal/keyring/` — desktop keyring session storage
- `internal/tui/` — Bubble Tea UI, mouse/key handlers, themes, and tests
- `internal/update/` — self-update checker and verified installer

Tag `vMAJOR.MINOR.PATCH` or `vMAJOR.MINOR.PATCH-rc.N` and push to publish via [release.yml](.github/workflows/release.yml). Local release check (Linux x86-64): `bash scripts/build-release.sh v1.0.0-rc.2 && bash scripts/test-install.sh`.
