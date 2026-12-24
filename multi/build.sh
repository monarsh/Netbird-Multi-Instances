#!/bin/bash
# Builds the release files into dist/multi. See HANDOVER.md for the packages it needs.
# Usage: multi/build.sh [tools|frontend|clients|ui|debs|windows|all]...
set -euo pipefail
cd "$(dirname "$0")/.."

UPSTREAM=$(cat multi/UPSTREAM_VERSION)
MULTI=$(cat multi/VERSION)
# The part after + orders the builds of one upstream release. ~ sorts a
# pre-release before its release.
export DEB_VERSION="${UPSTREAM}+multi$(tr - '~' <<<"$MULTI")"
# A release version must be a plain number in the Windows file properties.
WIN_VERSION="$UPSTREAM.0"
OUT=dist/multi
WIN=dist/netbird_windows_amd64
FILE_VERSION="${UPSTREAM}-multi${MULTI}"
PATH="$PATH:$(go env GOPATH)/bin"
COMMIT=$(git rev-parse --short HEAD)
# NetBird reports the upstream version, since servers decide on features by it.
LDFLAGS="-s -w -X github.com/netbirdio/netbird/version.version=$UPSTREAM -X github.com/netbirdio/netbird/client/internal/instance.BuildVersion=$MULTI -X main.commit=$COMMIT -X main.builtBy=multi"
mkdir -p "$OUT" "$WIN"

tools() {
  local wails; wails=$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)
  go install "github.com/wailsapp/wails/v3/cmd/wails3@$wails"
  go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@b66839b
  go install github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.43.4
}

frontend() {
  (cd client/ui && wails3 generate bindings -clean=true -ts)
  (cd client/ui/frontend && pnpm install --frozen-lockfile && pnpm build)
}

syso() { # output, manifest, product name
  goversioninfo -64 -icon client/ui/build/windows/icon.ico -manifest "$2" -product-name "$3" -copyright "NetBird GmbH" \
    -ver-major "${UPSTREAM%%.*}" -ver-minor "$(cut -d. -f2 <<<"$UPSTREAM")" -ver-patch "${UPSTREAM##*.}" -ver-build 0 \
    -file-version "$WIN_VERSION" -product-version "$FILE_VERSION" -o "$1"
}

clients() {
  for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -tags load_wgnt_from_rsrc,pkcs11 -ldflags "$LDFLAGS" -o "dist/linux_$arch/netbird" ./client
  done
  syso client/resources_windows_amd64.syso client/manifest.xml NetBird
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -tags load_wgnt_from_rsrc -ldflags "$LDFLAGS" -o "$WIN/netbird.exe" ./client
}

ui() {
  CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -trimpath -tags production -ldflags "$LDFLAGS" -o dist/linux_amd64/netbird-ui ./client/ui
  syso client/ui/resources_windows_amd64.syso client/ui/build/windows/wails.exe.manifest NetBird-UI
  CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc go build -trimpath -tags production -ldflags "$LDFLAGS -H windowsgui" -o "$WIN/netbird-ui.exe" ./client/ui
}

debs() {
  for arch in amd64 arm64; do
    DEB_ARCH=$arch nfpm package -p deb -f multi/packaging/netbird.yaml -t "$OUT/netbird_${FILE_VERSION}_linux_$arch.deb"
  done
  DEB_ARCH=amd64 nfpm package -p deb -f multi/packaging/netbird-ui.yaml -t "$OUT/netbird-ui_${FILE_VERSION}_linux_amd64.deb"
}

fetch() { # url, sha256, file
  [ -f "$3" ] || curl -fsSL --retry 3 -o "$3" "$1"
  echo "$2  $3" | sha256sum -c - >/dev/null || { rm -f "$3"; echo "checksum mismatch: $1" >&2; return 1; }
}

windows() {
  local dl=dist/downloads; mkdir -p "$dl/wintun" "$dl/nsis"
  fetch https://pkgs.netbird.io/wintun/wintun-0.14.1.zip 07c256185d6ee3652e09fa55c0b673e2624b565e02c4b9091c79ca7d2f24ef51 "$dl/wintun.zip"
  fetch https://pkgs.netbird.io/nsis/EnVar_plugin.zip e9aa92de351345ed82795251d838f1ae9041ba35af9d381a5780c7843b01f56a "$dl/envar.zip"
  fetch https://pkgs.netbird.io/nsis/ShellExecAsUser_amd64-Unicode.7z 0a55ea25c7330a92cec028eda8afcaf1b1a7092e0dfb77c21c8f654564b4ff9d "$dl/shellexec.7z"
  unzip -qo "$dl/wintun.zip" -d "$dl/wintun"; unzip -qo "$dl/envar.zip" -d "$dl/nsis"; 7z x -y -o"$dl/nsis" "$dl/shellexec.7z" >/dev/null
  cp "$dl/wintun/wintun/bin/amd64/wintun.dll" "$WIN/"
  wails3 generate webview2bootstrapper -dir client
  local plugins; plugins=$(dirname "$(find "$PWD/$dl/nsis" -ipath '*x86-unicode*' -iname 'EnVar.dll' | head -1)")
  find "$dl/nsis" -iname 'ShellExecAsUser.dll' -exec cp -n {} "$plugins/" \;
  APPVER="$WIN_VERSION" makensis -V2 -DARCH=amd64 "-X!addplugindir /x86-unicode \"$plugins\"" client/installer.nsis
  mv netbird-installer.exe "$OUT/netbird_installer_${FILE_VERSION}_windows_amd64.exe"
  rm -f "$OUT/netbird_${FILE_VERSION}_windows_amd64.zip"
  (cd "$WIN" && zip -q "$OLDPWD/$OUT/netbird_${FILE_VERSION}_windows_amd64.zip" netbird.exe netbird-ui.exe wintun.dll)
}

checksums() { (cd "$OUT" && sha256sum -- *.deb *.exe *.zip > SHA256SUMS && cat SHA256SUMS); }

[ $# -gt 0 ] || set -- all
for step in "$@"; do
  if [ "$step" = all ]; then tools; frontend; clients; ui; debs; windows; checksums; else "$step"; fi
done
