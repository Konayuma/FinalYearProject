#!/usr/bin/env bash
# Cross-build one bundle per target. The SQLite driver is pure Go, so no C toolchain is needed.
set -euo pipefail
targets=${TARGETS:-"linux/amd64 windows/amd64 darwin/amd64 darwin/arm64"}
go=${GO:-go}
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p release
rm -f release/white-cell-*.tar.gz release/white-cell-*.zip release/SHA256SUMS
for target in $targets; do
  os=${target%/*} arch=${target#*/}
  name=$os
  [[ $os == darwin ]] && name=macos
  ext=
  [[ $os == windows ]] && ext=.exe
  dest="$work/$target/white-cell"
  mkdir -p "$dest"/{bin,config,web,licenses,scripts,docs/evidence}
  for cmd in simulator controlplane; do
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch "$go" build -trimpath -o "$dest/bin/$cmd$ext" "./cmd/$cmd"
  done
  cp -r web/dist "$dest/web/"
  cp config/policy.json "$dest/config/"
  cp -r README.md PRD.md SRS.md TRACKER.md fixtures "$dest/"
  cp -r docs/evidence/. "$dest/docs/evidence/"
  cp scripts/benchmark.sh "$dest/scripts/"
  for pkg in react react-dom scheduler lucide-react @fontsource-variable/manrope @fontsource/ibm-plex-mono; do
    cp "web/node_modules/$pkg/LICENSE" "$dest/licenses/${pkg##*/}"
  done
  cp "$("$go" env GOROOT)/LICENSE" "$dest/licenses/go"
  # Every Go module linked into this target's executables.
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch "$go" list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/... | sort -u |
    while read -r path dir; do
      license=$(find "$dir" -maxdepth 1 -type f -iname 'LICEN[CS]E*' | sort | head -n 1)
      if [[ -z $license ]]; then echo "no license file for $path" >&2; exit 1; fi
      cp "$license" "$dest/licenses/${path//\//_}"
    done
  if [[ $os == windows ]]; then
    (cd "$work/$target" && zip -qr "$root/release/white-cell-$name-$arch.zip" white-cell)
  else
    tar -czf "release/white-cell-$name-$arch.tar.gz" -C "$work/$target" white-cell
  fi
done
(cd release && sha256sum white-cell-* > SHA256SUMS)
