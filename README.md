# TorrentCheap TUI

An unofficial Bubble Tea client for torrentcheap.com.

## Install or update

Only release candidates (RCs) are available right now. On Linux and macOS (x86-64 or ARM64), install the latest RC with

```sh
curl -fsSL https://raw.githubusercontent.com/Fluxonide/TorrentCheap-TUI/main/install.sh | sh -s -- rc
```

RC discovery needs jq or Python 3 and checks the 100 most recent releases. Replace `rc` with an exact tag such as `v1.0.0-rc.1` to pin a version. The installer checks SHA-256 before replacing `~/.local/bin/torrentcheap`. To change the installation directory, set `INSTALL_DIR` on the `sh` side of the pipe.

```sh
export PATH="$HOME/.local/bin:$PATH"
torrentcheap --version
torrentcheap
```

On Windows download the matching .exe from [GitHub Releases](https://github.com/Fluxonide/TorrentCheap-TUI/releases). Linux clipboard support requires wl-clipboard or xclip/xsel.

## Build and run locally

Run `./torrentcheap` in a terminal, or rebuild with `go build -o torrentcheap ./cmd/torrentcheap`. Set TC_EMAIL to prefill your email. The password is masked and never saved. On Linux, secret-tool stores your email and session tokens in the desktop keyring for automatic login. Expired access tokens refresh when loading a list. Run `./torrentcheap --logout` after closing the app to remove the saved session. Without an accessible keyring, login lasts only for this run.

## Controls

| Key | Action |
| --- | --- |
| t | Preview 21 themes with ↑/↓ or j/k. Enter saves and Esc cancels |
| m | Toggle compact mode |
| ? | Show keyboard shortcuts |
| Tab or 1–3 | Files, transfers (refreshes every 10 seconds), recent history |
| ↑ ↓ or j k | Move selection |
| PgUp PgDn or g G | Page or jump to first/last |
| Enter | Open folder or copy a file download URL |
| c | Copy a file or folder ZIP download URL |
| / then Enter | Filter the current list by name |
| Esc or ← | Clear filter or go up |
| a then Enter | Submit a magnet for all files. Esc cancels before submission |
| r | Refresh |
| q or Ctrl+C | Quit |

On Linux use wl-clipboard on Wayland or xclip/xsel on X11. Treat copied URLs as private. Paste into your browser or download manager to save files. Use only content you have permission to download.

Run `go test ./...` for offline tests. The optional read-only integration test uses TC_EMAIL and TC_TEST_PASSWORD. The service's web API can change.

## Layout

- `cmd/torrentcheap/` starts the app and handles logout.
- `internal/api/` handles authentication, HTTP requests, files and transfers.
- `internal/keyring/` saves and restores desktop sessions.
- `internal/tui/` contains the Bubble Tea model, keyboard and form handling, views, themes, and layout tests.
- `assets/logo.svg` is the [TorrentCheap icon](https://torrentcheap.com/icon.svg). The terminal header uses a braille rendering of this asset.

The theme picker and download dashboard take inspiration from [Flow](https://github.com/programmersd21/flow). The palette names and colors are local presets. The theme preference lives in `$XDG_CONFIG_HOME/torrentcheap-tui/theme` (normally `~/.config/torrentcheap-tui/theme`). The graph shows aggregate download speed samples collected while the Transfers tab is open. Compact mode hides the graph and frees two additional rows.

## Mouse controls

Click a tab to switch views, a folder to open it, or a breadcrumb to jump back. Right-click goes back or cancels a dialog. Scroll the wheel to move through rows. Click a file to select it, then click **c ZIP/link** to copy its download link. Click the theme name or **t theme**, scroll to preview colors, and click a palette to save it. Most terminals let you hold Shift while dragging to select text when mouse reporting is active.


## Publishing a release

Push the workflow and installer to main first. Tag the commit to release and push that tag. For a candidate, run

```sh
git tag v1.0.0-rc.1
git push origin v1.0.0-rc.1
```

For a stable release, run

```sh
git tag v1.0.0
git push origin v1.0.0
```

[Release workflow](.github/workflows/release.yml) tests the tagged source, builds six binaries, checks the installer, and publishes through the built-in GitHub Actions token. Tags must match `vMAJOR.MINOR.PATCH` or `vMAJOR.MINOR.PATCH-rc.N`. Each stable tag becomes Latest. Candidates are prereleases and leave Latest unchanged. Use a new tag for each build.

On Linux x86-64, run `bash scripts/build-release.sh v1.0.0-rc.1` followed by `bash scripts/test-install.sh` to test locally without publishing.
