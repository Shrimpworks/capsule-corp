#!/bin/bash
set -euo pipefail

if [[ $(uname -s) != Darwin ]]; then
  echo "Capsule Draft Viewer requires macOS." >&2
  exit 1
fi

cd "$(dirname "$0")/../native"
swift build --product CapsuleApp --disable-automatic-resolution
swift build --product capsule --disable-automatic-resolution
bin=$(swift build --show-bin-path --disable-automatic-resolution)

# A fresh directory keeps stale bundles out without deleting a previous build.
output=$(mktemp -d "$PWD/.build/viewer.XXXXXX")
app="$output/Capsule Draft Viewer.app"
contents="$app/Contents"
mkdir -p "$contents/MacOS" "$contents/Resources"
cp "$bin/CapsuleApp" "$contents/MacOS/CapsuleApp"
cp "$bin/capsule" "$contents/MacOS/capsule"
for resource in "$bin"/*.bundle; do
  if [[ -d "$resource" ]]; then
    cp -R "$resource" "$contents/Resources/"
  fi
done

cat > "$contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>CapsuleApp</string>
  <key>CFBundleIdentifier</key><string>local.capsule.dev.draft-viewer</string>
  <key>CFBundleName</key><string>Capsule Draft Viewer</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>14.0</string>
  <key>NSPrincipalClass</key><string>NSApplication</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
plutil -lint "$contents/Info.plist"
printf '%s\nopen %q\n' "$app" "$app"
