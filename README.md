# TorrentCheap TUI

An unofficial Bubble Tea terminal client for [torrentcheap.com](https://torrentcheap.com).

![TorrentCheap TUI](assets/banner.png)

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

## Run

```sh
torrentcheap
```

**Startup & Session:**
- `torrentcheap --version` / `-v`: print the installed version and exit.
- `torrentcheap --logout`: clear the saved session from the keyring and fallback file.
- `TC_EMAIL=you@example.com torrentcheap`: prefill the sign-in email field.
- **Remember login:** enabled by default on the sign-in screen (`Tab` or click to toggle). Sessions are saved in the Linux desktop keyring via `secret-tool`, with a `0600` file fallback at `~/.config/torrentcheap-tui/session.json` (`$XDG_CONFIG_HOME`), and auto-restored on startup.
- **Updates:** versioned builds check GitHub for updates on startup and update in-place with `u`.

## Build from source

```sh
go build -o torrentcheap ./cmd/torrentcheap && ./torrentcheap
```

## Controls

Press `?` in-app for all shortcuts.

- **Navigate:** `↑`/`↓` or `j`/`k`, `Enter`/`→`/`l` to open, `Esc`/`Backspace`/`←`/`h` to go back, `1`/`2`/`Tab` to switch between **Files** and **Tasks** (`H` history, `f` failed tasks), `/` to filter, `s` to sort, `r` to refresh
- **Actions:** `a` add magnet or URL, `o`/`Space` actions menu, `d` download in browser / folder ZIP, `c` copy download link, `D` save to Google Drive, `S` save to S3 storage, `n` new folder, `e` rename, `x`/`Delete` delete or stop
- **Account & UI:** `p` My account (storage, download/Drive slots, `f` pick files, `c` cloud storage), `t` themes, `m` compact mode, `u` updates, `L` log out, `q` quit
- **Mouse:** click tabs, folders, breadcrumbs, or `⋮`; scroll to move; right-click to go back
- **Select & Copy:** drag to select text, `y` to copy, `Esc` to clear (`Ctrl+C` always quits; `Shift+drag` for native `Ctrl+Shift+C`)

## Development

```sh
go test ./...
```

Tag `vMAJOR.MINOR.PATCH` (or `-rc.N`) and push to publish via [release.yml](.github/workflows/release.yml).
