#!/bin/sh
# Keep all work inside a function so a truncated pipe cannot run a partial uninstall.
uninstall_torrentcheap() (
  set -eu
  fail() { printf 'torrentcheap: %s\n' "$*" >&2; exit 1; }
  purge=no
  for arg in "$@"; do
    case "$arg" in
      --purge|-p) purge=yes ;;
      *) fail "Unknown option: $arg (supported: --purge)" ;;
    esac
  done

  dest=${INSTALL_DIR:-"$HOME/.local/bin"}
  bin=$dest/torrentcheap
  [ ! -d "$bin" ] || fail "Target is a directory: $bin"

  removed=no
  if [ -e "$bin" ] || [ -L "$bin" ]; then
    rm -f "$bin"
    echo "Removed $bin"
    removed=yes
  elif [ -z "${INSTALL_DIR:-}" ]; then
    alt=$(command -v torrentcheap 2>/dev/null || true)
    if [ -n "$alt" ] && [ -e "$alt" ] && [ ! -d "$alt" ]; then
      rm -f "$alt"
      echo "Removed $alt"
      removed=yes
    fi
  fi

  if [ "$removed" = no ]; then
    echo "TorrentCheap binary not found in $dest"
  fi

  case $(uname -s) in
    Darwin) cfg="$HOME/Library/Application Support/torrentcheap-tui" ;;
    *) cfg=${XDG_CONFIG_HOME:-"$HOME/.config"}/torrentcheap-tui ;;
  esac

  if [ "$purge" = yes ]; then
    if command -v secret-tool >/dev/null 2>&1; then
      secret-tool clear application torrentcheap-tui >/dev/null 2>&1 || true
    fi
    if [ -d "$cfg" ]; then
      rm -rf "$cfg"
      echo "Removed $cfg"
    fi
  elif [ -d "$cfg" ]; then
    echo "Kept config in $cfg (pass --purge to remove)"
  fi
)
uninstall_torrentcheap "$@"
