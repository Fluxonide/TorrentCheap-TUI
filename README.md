# TorrentCheap TUI

An unofficial Bubble Tea terminal client for [torrentcheap.com](https://torrentcheap.com).

## Install

**Linux & macOS** (`x86_64` / `arm64`, installs to `~/.local/bin`):

```sh
curl -fsSL https://raw.githubusercontent.com/Fluxonide/TorrentCheap-TUI/main/install.sh | sh -s -- rc
```

**Uninstall** (pass `--purge` to also remove saved config and session):

```sh
curl -fsSL https://raw.githubusercontent.com/Fluxonide/TorrentCheap-TUI/main/uninstall.sh | sh
```

**Windows** — download the `.exe` from [GitHub Releases](https://github.com/Fluxonide/TorrentCheap-TUI/releases).

> Linux clipboard requires `wl-clipboard` (Wayland) or `xclip`/`xsel` (X11).

## Build & Run

```sh
go build -o torrentcheap ./cmd/torrentcheap && ./torrentcheap
```

- `TC_EMAIL` prefills the login email; `--logout` clears the saved session (stored in the Linux desktop keyring via `secret-tool`).
- Versioned builds auto-check GitHub for updates and update in-place with `u`.

## Controls

Press `?` in-app for all shortcuts.

- **Navigate:** `↑`/`↓` or `j`/`k`, `Enter` to open/copy link, `Esc`/`Backspace` to go back, `1`/`2`/`Tab` to switch views, `/` to filter, `q` to quit
- **Mouse:** click tabs, folders, breadcrumbs, or `⋮`; scroll to move; right-click to go back
- **Select & Copy:** drag to select text, `Ctrl+C` or `y` to copy, `Esc` to clear (`Ctrl+C` quits with no selection)

## Development

```sh
go test ./...
```

Tag `vMAJOR.MINOR.PATCH` (or `-rc.N`) and push to publish via [release.yml](.github/workflows/release.yml).
