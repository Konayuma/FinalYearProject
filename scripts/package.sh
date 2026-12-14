#!/usr/bin/env bash
set -euo pipefail
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
dest="$work/white-cell"
mkdir -p "$dest"/{bin,config,web,licenses,scripts,docs/evidence} release
cp bin/{simulator,controlplane} "$dest/bin/"
cp -r web/dist "$dest/web/"
cp config/policy.json "$dest/config/"
cp -r README.md PRD.md SRS.md TRACKER.md fixtures "$dest/"
cp -r docs/evidence/. "$dest/docs/evidence/"
cp scripts/benchmark.sh "$dest/scripts/"
for pkg in react react-dom scheduler lucide-react @fontsource-variable/manrope @fontsource/ibm-plex-mono; do
 cp "web/node_modules/$pkg/LICENSE" "$dest/licenses/${pkg##*/}"
done
go=${GO:-go}
cp "$("$go" env GOROOT)/LICENSE" "$dest/licenses/go"
cp "$("$go" list -m -f '{{.Dir}}' github.com/mattn/go-sqlite3)/LICENSE" "$dest/licenses/sqlite-driver"
tar -czf release/white-cell-linux-amd64.tar.gz -C "$work" white-cell
sha256sum release/white-cell-linux-amd64.tar.gz > release/SHA256SUMS
