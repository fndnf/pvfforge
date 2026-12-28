#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

VERSION="${1:-$(git describe --tags --exact-match 2>/dev/null || echo "v0.1.0-dev")}"
OUT_DIR="${2:-$ROOT_DIR/dist/release/$VERSION}"
SHORT_VER="${VERSION#v}"
SHORT_VER="${SHORT_VER%%-*}"

export CGO_ENABLED=0

echo "==> Generating embedded knowledge base..."
go generate ./internal/kb

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

build_darwin() {
  local arch="$1"
  local pkg_dir="$STAGE_DIR/darwin-$arch"
  local app_dir="$pkg_dir/PvfForge.app"
  local macos_dir="$app_dir/Contents/MacOS"
  local res_dir="$app_dir/Contents/Resources"
  local zip_path="$OUT_DIR/PvfForge-${VERSION}-darwin-${arch}.zip"

  echo "==> Building darwin/${arch} (${VERSION})..."
  mkdir -p "$macos_dir" "$res_dir"
  GOOS=darwin GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X pvfforge/internal/app.Version=${VERSION}" \
    -o "$macos_dir/pvfforge" ./cmd/pvfforge
  chmod +x "$macos_dir/pvfforge"
  cp "$ROOT_DIR/assets/icon/PvfForge.icns" "$res_dir/AppIcon.icns"

  cat > "$app_dir/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleExecutable</key>
  <string>pvfforge</string>
  <key>CFBundleIconFile</key>
  <string>AppIcon</string>
  <key>CFBundleIdentifier</key>
  <string>io.github.fndnf.pvfforge</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>PvfForge</string>
  <key>CFBundleDisplayName</key>
  <string>PvfForge</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>${SHORT_VER}</string>
  <key>CFBundleVersion</key>
  <string>${VERSION}</string>
  <key>LSMinimumSystemVersion</key>
  <string>12.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
EOF

  ln -s "PvfForge.app/Contents/MacOS/pvfforge" "$pkg_dir/pvfforge"

  (cd "$pkg_dir" && zip -qry "$zip_path" PvfForge.app pvfforge)
  echo "    -> $zip_path"
}

build_windows() {
  local arch="$1"
  local pkg_dir="$STAGE_DIR/windows-$arch"
  local zip_path="$OUT_DIR/PvfForge-${VERSION}-windows-${arch}.zip"

  echo "==> Building windows/${arch} (${VERSION})..."
  mkdir -p "$pkg_dir"
  GOOS=windows GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -H=windowsgui -X pvfforge/internal/app.Version=${VERSION}" \
    -o "$pkg_dir/PvfForge.exe" ./cmd/pvfforge

  (cd "$pkg_dir" && zip -qr "$zip_path" PvfForge.exe)
  echo "    -> $zip_path"
}

build_darwin arm64
build_darwin amd64
build_windows amd64
build_windows arm64

echo "==> Writing SHA256SUMS.txt..."
(
  cd "$OUT_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum PvfForge-*.zip > SHA256SUMS.txt
  else
    shasum -a 256 PvfForge-*.zip > SHA256SUMS.txt
  fi
)

echo "==> Release artifacts ready in $OUT_DIR:"
ls -lh "$OUT_DIR"
