#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

APP_ARCH="${APP_ARCH:-$(uname -m)}"
BUILD_NUMBER="${BUILD_NUMBER:-1}"

case "$APP_ARCH" in
  arm64|aarch64)
    APP_ARCH=arm64
    EXPECTED_GOARCH=arm64
    ;;
  x86_64|amd64)
    APP_ARCH=x86_64
    EXPECTED_GOARCH=amd64
    ;;
  *)
    echo "Unsupported APP_ARCH: $APP_ARCH" >&2
    exit 1
    ;;
esac

ACTUAL_GOARCH="$(go env GOARCH)"
if [[ "$ACTUAL_GOARCH" != "$EXPECTED_GOARCH" ]]; then
  echo "Go architecture mismatch: expected $EXPECTED_GOARCH, got $ACTUAL_GOARCH" >&2
  exit 1
fi

BREW_PREFIX="$(brew --prefix)"
GTK_PREFIX="$(brew --prefix gtk4)"
GLIB_PREFIX="$(brew --prefix glib)"
GDK_PIXBUF_PREFIX="$(brew --prefix gdk-pixbuf)"
FONTCONFIG_PREFIX="$(brew --prefix fontconfig)"
PANGO_PREFIX="$(brew --prefix pango)"
HICOLOR_PREFIX="$(brew --prefix hicolor-icon-theme)"

APP="$ROOT/The Loader.app"
CONTENTS="$APP/Contents"
MACOS="$CONTENTS/MacOS"
HELPERS="$CONTENTS/Helpers"
FRAMEWORKS="$CONTENTS/Frameworks"
RESOURCES="$CONTENTS/Resources"
GTK_RESOURCES="$RESOURCES/gtk"

rm -rf "$APP" "$ROOT/dmg-root" "$ROOT/The-Loader-macos-${APP_ARCH}.dmg"
mkdir -p "$MACOS" "$HELPERS" "$FRAMEWORKS" "$RESOURCES" "$GTK_RESOURCES"

export CGO_ENABLED=1
export PKG_CONFIG_PATH="$GTK_PREFIX/lib/pkgconfig:$BREW_PREFIX/lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}"

# Build the GUI against the native macOS Quartz GTK backend supplied by Homebrew.
go build -trimpath -o "$MACOS/the-loader-bin" .

# The native-messaging host has no GTK dependency and is built as a self-contained Go binary.
CGO_ENABLED=0 go build -trimpath -o "$HELPERS/the-loader-native-host" ./browser/native
chmod 755 "$MACOS/the-loader-bin" "$HELPERS/the-loader-native-host"

# Keep the Firefox extension in the app bundle. The host manifest is installed on app launch.
install -m 644 browser/extension/the-loader.xpi "$RESOURCES/the-loader.xpi"

# Build the macOS application icon.
sips -s format icns app-icon.png --out "$RESOURCES/AppIcon.icns" >/dev/null

cat > "$CONTENTS/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>The Loader</string>
  <key>CFBundleDisplayName</key><string>The Loader</string>
  <key>CFBundleIdentifier</key><string>com.theloader.app</string>
  <key>CFBundleExecutable</key><string>the-loader</string>
  <key>CFBundleIconFile</key><string>AppIcon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>1.0.0</string>
  <key>CFBundleVersion</key><string>${BUILD_NUMBER}</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>CFBundleURLTypes</key>
  <array>
    <dict>
      <key>CFBundleURLName</key><string>Magnet link</string>
      <key>CFBundleURLSchemes</key><array><string>magnet</string></array>
    </dict>
  </array>
  <key>CFBundleDocumentTypes</key>
  <array>
    <dict>
      <key>CFBundleTypeName</key><string>Torrent file</string>
      <key>CFBundleTypeRole</key><string>Viewer</string>
      <key>LSItemContentTypes</key><array><string>org.bittorrent.torrent</string></array>
    </dict>
  </array>
  <key>UTImportedTypeDeclarations</key>
  <array>
    <dict>
      <key>UTTypeIdentifier</key><string>org.bittorrent.torrent</string>
      <key>UTTypeConformsTo</key><array><string>public.data</string></array>
      <key>UTTypeTagSpecification</key>
      <dict>
        <key>public.filename-extension</key><array><string>torrent</string></array>
      </dict>
    </dict>
  </array>
</dict>
</plist>
PLIST

# Copy GTK's runtime data into the bundle. Dylibs are handled separately below.
copy_dir() {
  local source="$1"
  local destination="$2"
  if [[ -d "$source" ]]; then
    mkdir -p "$(dirname "$destination")"
    ditto "$source" "$destination"
  fi
}

copy_dir "$GTK_PREFIX/share/gtk-4.0" "$GTK_RESOURCES/share/gtk-4.0"
copy_dir "$GLIB_PREFIX/share/glib-2.0/schemas" "$GTK_RESOURCES/share/glib-2.0/schemas"
copy_dir "$HICOLOR_PREFIX/share/icons/hicolor" "$GTK_RESOURCES/share/icons/hicolor"
copy_dir "$GTK_PREFIX/share/themes/Adwaita" "$GTK_RESOURCES/share/themes/Adwaita"
copy_dir "$FONTCONFIG_PREFIX/etc/fonts" "$GTK_RESOURCES/etc/fonts"
copy_dir "$PANGO_PREFIX/etc/pango" "$GTK_RESOURCES/etc/pango"

# GTK discovers image loaders and GIO modules dynamically, so copying only the
# main executable's linked dylibs is not enough. Preserve their directory layout.
PLUGIN_BINARIES=()
copy_modules() {
  local source_root="$1"
  local destination_root="$2"
  [[ -d "$source_root" ]] || return 0

  # Resolve Homebrew's opt symlink before walking it; find does not recurse
  # through a symlink passed as its starting path on macOS.
  source_root="$(cd "$source_root" && pwd -P)"
  while IFS= read -r -d '' source_file; do
    local relative_path="${source_file#"$source_root/"}"
    local destination="$GTK_RESOURCES/$destination_root/$relative_path"
    mkdir -p "$(dirname "$destination")"
    ditto "$source_file" "$destination"
    chmod 755 "$destination"
    PLUGIN_BINARIES+=( -x "$destination" )
  done < <(find "$source_root" -type f \( -name '*.dylib' -o -name '*.so' \) -print0)
}

copy_modules "$GDK_PIXBUF_PREFIX/lib/gdk-pixbuf-2.0" "lib/gdk-pixbuf-2.0"
copy_modules "$GLIB_PREFIX/lib/gio/modules" "lib/gio/modules"
copy_modules "$GTK_PREFIX/lib/gtk-4.0" "lib/gtk-4.0"

# The loader-query utility is used at launch to generate a cache containing the
# final installed app path rather than the temporary GitHub Actions workspace.
QUERY_TOOL="$GDK_PIXBUF_PREFIX/bin/gdk-pixbuf-query-loaders"
if [[ -x "$QUERY_TOOL" ]]; then
  install -m 755 "$QUERY_TOOL" "$MACOS/gdk-pixbuf-query-loaders"
  PLUGIN_BINARIES+=( -x "$MACOS/gdk-pixbuf-query-loaders" )
else
  echo "Missing gdk-pixbuf-query-loaders at $QUERY_TOOL" >&2
  exit 1
fi

GIO_QUERY_TOOL="$GLIB_PREFIX/bin/gio-querymodules"
if [[ -x "$GIO_QUERY_TOOL" ]]; then
  install -m 755 "$GIO_QUERY_TOOL" "$MACOS/gio-querymodules"
  PLUGIN_BINARIES+=( -x "$MACOS/gio-querymodules" )
else
  echo "Missing gio-querymodules at $GIO_QUERY_TOOL" >&2
  exit 1
fi

# Tell dylibbundler where Homebrew keeps the transitive dependencies.
SEARCH_ARGS=( -s "$BREW_PREFIX/lib" -s "$GTK_PREFIX/lib" -s "$GLIB_PREFIX/lib" -s "$GDK_PIXBUF_PREFIX/lib" )
while IFS= read -r dependency; do
  [[ -n "$dependency" ]] || continue
  dependency_prefix="$(brew --prefix "$dependency")"
  [[ -d "$dependency_prefix/lib" ]] && SEARCH_ARGS+=( -s "$dependency_prefix/lib" )
done < <(brew deps --recursive gtk4)

# Copy and rewrite linked libraries for the GUI binary, the dynamically loaded
# GTK/GIO/GdkPixbuf modules, and the query utility.
dylibbundler \
  -od \
  -b \
  -x "$MACOS/the-loader-bin" \
  "${PLUGIN_BINARIES[@]}" \
  -d "./The Loader.app/Contents/Frameworks/" \
  -p '@executable_path/../Frameworks/' \
  "${SEARCH_ARGS[@]}"

# The launcher makes the bundle relocatable and registers Firefox's per-user
# native messaging manifest. It is refreshed each time the app starts, so moving
# The Loader.app after installation does not leave a stale Firefox path.
cat > "$MACOS/the-loader" <<'LAUNCHER'
#!/bin/bash
set -euo pipefail

CONTENTS="$(cd "$(dirname "$0")/.." && pwd)"
RESOURCES="$CONTENTS/Resources"
GTK_RESOURCES="$RESOURCES/gtk"
HELPERS="$CONTENTS/Helpers"

export DYLD_FALLBACK_LIBRARY_PATH="$CONTENTS/Frameworks${DYLD_FALLBACK_LIBRARY_PATH:+:$DYLD_FALLBACK_LIBRARY_PATH}"
export DYLD_FRAMEWORK_PATH="$CONTENTS/Frameworks${DYLD_FRAMEWORK_PATH:+:$DYLD_FRAMEWORK_PATH}"
export GTK_DATA_PREFIX="$GTK_RESOURCES"
export GTK_EXE_PREFIX="$GTK_RESOURCES"
export GTK_PATH="$GTK_RESOURCES/lib/gtk-4.0"
export XDG_DATA_DIRS="$GTK_RESOURCES/share${XDG_DATA_DIRS:+:$XDG_DATA_DIRS}"
export GSETTINGS_SCHEMA_DIR="$GTK_RESOURCES/share/glib-2.0/schemas"
export GIO_EXTRA_MODULES="$GTK_RESOURCES/lib/gio/modules"
if [[ -d "$GTK_RESOURCES/etc/fonts" ]]; then export FONTCONFIG_PATH="$GTK_RESOURCES/etc/fonts"; fi
if [[ -f "$GTK_RESOURCES/etc/fonts/fonts.conf" ]]; then export FONTCONFIG_FILE="$GTK_RESOURCES/etc/fonts/fonts.conf"; fi
if [[ -d "$GTK_RESOURCES/etc/pango" ]]; then export PANGO_SYSCONFDIR="$GTK_RESOURCES/etc"; fi

shopt -s nullglob

# Rebuild the GdkPixbuf cache using the bundle's actual path.
LOADER_DIR="$(find "$GTK_RESOURCES/lib/gdk-pixbuf-2.0" -type d -name loaders -print -quit 2>/dev/null || true)"
if [[ -n "$LOADER_DIR" && -d "$LOADER_DIR" ]]; then
  CACHE_FILE="${TMPDIR:-/tmp}/the-loader-gdk-pixbuf-${UID}.cache"
  loaders=( "$LOADER_DIR"/*.dylib "$LOADER_DIR"/*.so )
  if (( ${#loaders[@]} )); then
    export GDK_PIXBUF_MODULEDIR="$LOADER_DIR"
    "$CONTENTS/MacOS/gdk-pixbuf-query-loaders" "${loaders[@]}" > "$CACHE_FILE"
    export GDK_PIXBUF_MODULE_FILE="$CACHE_FILE"
  fi
fi

# GIO modules also require a cache. Build it in a writable per-user temp
# directory because /Applications/The Loader.app may not be writable.
GIO_SOURCE_DIR="$GTK_RESOURCES/lib/gio/modules"
if [[ -d "$GIO_SOURCE_DIR" ]]; then
  gio_modules=( "$GIO_SOURCE_DIR"/*.dylib "$GIO_SOURCE_DIR"/*.so )
  if (( ${#gio_modules[@]} )); then
    GIO_RUNTIME_DIR="${TMPDIR:-/tmp}/the-loader-gio-modules-${UID}"
    rm -rf "$GIO_RUNTIME_DIR"
    mkdir -p "$GIO_RUNTIME_DIR"
    cp -f "${gio_modules[@]}" "$GIO_RUNTIME_DIR/"
    "$CONTENTS/MacOS/gio-querymodules" "$GIO_RUNTIME_DIR"
    export GIO_EXTRA_MODULES="$GIO_RUNTIME_DIR"
  fi
fi

# Firefox reads native messaging manifests from this per-user directory.
FIREFOX_HOST_DIR="$HOME/Library/Application Support/Mozilla/NativeMessagingHosts"
FIREFOX_HOST_MANIFEST="$FIREFOX_HOST_DIR/the_loader.json"
FIREFOX_HOST="$HELPERS/the-loader-native-host"
if [[ -x "$FIREFOX_HOST" ]]; then
  mkdir -p "$FIREFOX_HOST_DIR"
  TEMP_MANIFEST="$FIREFOX_HOST_MANIFEST.tmp.$$"
  printf '{\n  "name": "the_loader",\n  "description": "The-Loader native messaging host",\n  "path": "%s",\n  "type": "stdio",\n  "allowed_extensions": ["the-loader@example.local"]\n}\n' "$FIREFOX_HOST" > "$TEMP_MANIFEST"
  chmod 644 "$TEMP_MANIFEST"
  mv -f "$TEMP_MANIFEST" "$FIREFOX_HOST_MANIFEST"
fi

exec "$CONTENTS/MacOS/the-loader-bin" "$@"
LAUNCHER
chmod 755 "$MACOS/the-loader"

# Include an easy one-click way to open the bundled XPI in Firefox.
mkdir -p "$ROOT/dmg-root"
ditto "$APP" "$ROOT/dmg-root/The Loader.app"
ln -s /Applications "$ROOT/dmg-root/Applications"
cat > "$ROOT/dmg-root/Install Firefox Extension.command" <<'INSTALLER'
#!/bin/bash
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
XPI="$HERE/The Loader.app/Contents/Resources/the-loader.xpi"
if [[ ! -f "$XPI" ]]; then
  echo "The Loader.app was not found beside this installer."
  read -r -p "Press Enter to close..."
  exit 1
fi
if ! open -a "Firefox" "$XPI"; then
  open "$XPI"
fi
INSTALLER
chmod 755 "$ROOT/dmg-root/Install Firefox Extension.command"
cat > "$ROOT/dmg-root/Read Me.txt" <<'README'
The Loader for macOS

1. Drag The Loader.app into Applications.
2. Open The Loader.app. On first launch, it registers the Firefox native-messaging
   host for your macOS user. The registration is refreshed if you move the app.
3. To enable Firefox download handoff, double-click Install Firefox Extension.command
   and approve the extension installation in Firefox.

The first launch may require Control-click > Open because this build is not
Developer ID signed or notarized.
README

# Ad-hoc sign the completed bundle after the launcher and all nested libraries
# have been placed. This is not Developer ID signing or notarization.
codesign --force --deep --sign - "$APP"
codesign --verify --deep --strict "$APP"

# Fail the build if a Homebrew absolute path remains in a linked dependency.
while IFS= read -r -d '' binary; do
  if file "$binary" | grep -q 'Mach-O'; then
    if otool -L "$binary" | grep -F "$BREW_PREFIX/" >/dev/null; then
      echo "Unbundled Homebrew dependency remains in $binary" >&2
      otool -L "$binary" >&2
      exit 1
    fi
  fi
done < <(find "$APP" -type f -print0)

hdiutil create \
  -volname "The Loader" \
  -srcfolder "$ROOT/dmg-root" \
  -ov \
  -format UDZO \
  "$ROOT/The-Loader-macos-${APP_ARCH}.dmg"

ls -lh "$ROOT/The-Loader-macos-${APP_ARCH}.dmg"
