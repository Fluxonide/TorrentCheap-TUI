#!/usr/bin/env bash
# Run from the project root after build-release.sh on Linux x86-64.
set -euo pipefail
temp=$(mktemp -d)
trap 'rm -rf "$temp"' EXIT
export INSTALL_DIR="$temp/bin" PATH="$temp:$PATH" FIXTURE="$PWD/dist"
cat > "$temp/curl" <<'MOCK'
#!/bin/sh
set -eu
while [ "$1" != -o ]; do url=$1; shift; done
case "$url" in
  */latest/download/version.txt) echo v1.0.0 > "$2" ;;
  */releases?per_page=100) cat > "$2" <<'JSON'
[{"tag_name":"v1.1.0-rc.1","published_at":"2026-01-01","prerelease":true,"draft":false},
 {"tag_name":"v1.1.0-rc.2","published_at":"2026-01-02","prerelease":true,"draft":false},
 {"tag_name":"v1.1.0-rc.3","published_at":"2026-01-03","prerelease":true,"draft":true}]
JSON
  ;;
  */download/"$EXPECT"/*)
    cp "$FIXTURE/${url##*/}" "$2"
    if [ "${CORRUPT:-}" = yes ] && [ "${url##*/}" != checksums.txt ]; then echo bad >> "$2"; fi ;;
  *) echo "Unexpected URL: $url" >&2; exit 1 ;;
esac
MOCK
chmod +x "$temp/curl"
EXPECT=v1.0.0 sh < install.sh
EXPECT=v1.1.0-rc.2 sh -s -- rc < install.sh
EXPECT=v1.1.0-rc.1 sh -s -- v1.1.0-rc.1 < install.sh
test "$("$INSTALL_DIR/torrentcheap" --version)" = "torrentcheap $(cat dist/version.txt)"
if EXPECT=v1.0.0 CORRUPT=yes sh < install.sh; then exit 1; fi
cmp "$INSTALL_DIR/torrentcheap" dist/torrentcheap-linux-amd64
export XDG_CONFIG_HOME="$temp/cfg"
mkdir -p "$XDG_CONFIG_HOME/torrentcheap-tui"
touch "$XDG_CONFIG_HOME/torrentcheap-tui/theme"
sh < uninstall.sh
test ! -e "$INSTALL_DIR/torrentcheap"
test -d "$XDG_CONFIG_HOME/torrentcheap-tui"
sh -s -- --purge < uninstall.sh
test ! -e "$XDG_CONFIG_HOME/torrentcheap-tui"
echo 'Installer checks passed'
