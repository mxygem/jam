#!/bin/sh
# Builds jam from this checkout and installs it as /Applications/jam.app
# (or the folder given as the first argument). Run it again to update.
#
#   ./packaging/macos/install.sh            # pull, build, install
#   ./packaging/macos/install.sh --no-pull  # build what is checked out
#   JAM_APP_DIR=~/Applications ./packaging/macos/install.sh
set -eu

repo=$(cd "$(dirname "$0")/../.." && pwd)
dest=${JAM_APP_DIR:-/Applications}
app="$dest/jam.app"

cd "$repo"
if [ "${1:-}" != "--no-pull" ]; then
	git pull --ff-only || echo "git pull failed; building what is checked out"
fi
version=$(git rev-parse --short HEAD 2>/dev/null || echo dev)

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Building jam $version..."
mkdir -p "$tmp/jam.app/Contents/MacOS" "$tmp/jam.app/Contents/Resources"
CGO_ENABLED=0 go build -trimpath -o "$tmp/jam.app/Contents/MacOS/jam" ./cmd/jam

iconset="$tmp/jam.iconset"
mkdir "$iconset"
for s in 16 32 128 256 512; do
	sips -z "$s" "$s" assets/icon/icon-1024.png --out "$iconset/icon_${s}x${s}.png" >/dev/null
	d=$((s * 2))
	sips -z "$d" "$d" assets/icon/icon-1024.png --out "$iconset/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$tmp/jam.app/Contents/Resources/jam.icns"

cat >"$tmp/jam.app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>jam</string>
  <key>CFBundleDisplayName</key><string>jam</string>
  <key>CFBundleIdentifier</key><string>dev.mxy.jam</string>
  <key>CFBundleExecutable</key><string>jam</string>
  <key>CFBundleIconFile</key><string>jam</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>0.0.0</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSApplicationCategoryType</key><string>public.app-category.music-games</string>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
EOF

codesign --force --deep --sign - "$tmp/jam.app" >/dev/null 2>&1 || true

if pgrep -xq jam; then
	echo "jam is running; the new version takes over next launch."
fi
rm -rf "$app"
mkdir -p "$dest"
mv "$tmp/jam.app" "$app"
touch "$app"
echo "Installed $app ($version)"

if ! command -v ffmpeg >/dev/null 2>&1 && [ ! -x /opt/homebrew/bin/ffmpeg ] && [ ! -x /usr/local/bin/ffmpeg ]; then
	echo "Note: ffmpeg isn't installed, so opus/flac songs won't play. Run: brew install ffmpeg"
fi
