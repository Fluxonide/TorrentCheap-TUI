# TorrentCheap TUI

An unofficial Bubble Tea client for torrentcheap.com. Run `./torrentcheap` in a terminal, or rebuild with `go build -o torrentcheap ./cmd/torrentcheap`. Set TC_EMAIL to prefill your email. The password is masked and never saved. On Linux, secret-tool stores your email and session tokens in the desktop keyring for automatic login. Expired access tokens refresh when loading a list. Run `./torrentcheap --logout` after closing the app to remove the saved session. Without an accessible keyring, login lasts only for this run.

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
