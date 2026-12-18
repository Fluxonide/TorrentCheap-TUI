#!/bin/sh
# Keep all work inside a function so a truncated pipe cannot run a partial install.
install_torrentcheap() (
  set -eu
  fail() { printf 'torrentcheap: %s\n' "$*" >&2; exit 1; }
  fetch() { curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 "$1" -o "$2"; }
  repo=Fluxonide/TorrentCheap-TUI
  releases=https://github.com/$repo/releases
  dest=${INSTALL_DIR:-"$HOME/.local/bin"}
  case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) fail "Use Linux or macOS, or download the Windows executable from $releases" ;;
  esac
  case $(uname -m) in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) fail "Unsupported CPU architecture" ;;
  esac
  asset=torrentcheap-$os-$arch
  mkdir -p "$dest"
  tmp=$(mktemp -d "$dest/.torrentcheap.XXXXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM
  case ${1:-stable} in
    stable)
      fetch "$releases/latest/download/version.txt" "$tmp/version" || fail "No stable release available or download failed"
      tag=$(cat "$tmp/version")
      ;;
    rc)
      fetch "https://api.github.com/repos/$repo/releases?per_page=100" "$tmp/releases"
      if command -v jq >/dev/null 2>&1; then
        tag=$(jq -r '[.[] | select(.prerelease and (.draft | not) and (.tag_name | test("^v[0-9]+[.][0-9]+[.][0-9]+-rc[.][0-9]+$")))] | max_by(.published_at).tag_name // empty' "$tmp/releases")
      elif command -v python3 >/dev/null 2>&1; then
        tag=$(python3 -c 'import json,re,sys
rows=(r for r in json.load(sys.stdin) if r["prerelease"] and not r["draft"] and re.fullmatch(r"v\d+\.\d+\.\d+-rc\.\d+",r["tag_name"]))
print(max(rows,key=lambda r:r["published_at"],default={}).get("tag_name",""))' < "$tmp/releases")
      else
        fail "RC discovery needs jq or python3. You can also specify an exact tag."
      fi
      [ -n "$tag" ] || fail "No RC found in the latest 100 releases"
      ;;
    *) tag=$1 ;;
  esac
  case "$tag" in *[!v0-9.rc-]*) fail "Invalid release tag" ;; esac
  printf '%s\n' "$tag" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$' || fail "Expected stable, rc, or a version tag"
  if [ "${1:-stable}" = stable ]; then
    case "$tag" in *-*) fail "Stable channel returned a prerelease" ;; esac
  fi
  url=$releases/download/$tag
  echo "Installing TorrentCheap $tag ($os/$arch)"
  fetch "$url/checksums.txt" "$tmp/checksums"
  fetch "$url/$asset" "$tmp/$asset"
  expected=$(awk -v name="$asset" '$2 == name {print $1}' "$tmp/checksums")
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum < "$tmp/$asset")
  else
    actual=$(shasum -a 256 < "$tmp/$asset")
  fi
  [ "${#expected}" = 64 ] && [ "${actual%% *}" = "$expected" ] || fail "SHA-256 verification failed"
  chmod 755 "$tmp/$asset"
  [ ! -d "$dest/torrentcheap" ] || fail "Target is a directory"
  mv -f "$tmp/$asset" "$dest/torrentcheap"
  echo "Installed $dest/torrentcheap"
  case ":$PATH:" in *":$dest:"*) ;; *) echo "Add $dest to your PATH to run torrentcheap" ;; esac
)
install_torrentcheap "$@"
