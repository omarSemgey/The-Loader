#!/usr/bin/env bash
# Run inside an MSYS2 UCRT64 shell.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

PREFIX=/ucrt64
STAGE="$ROOT/windows-root"
ISCC="${ISCC:-/c/Program Files (x86)/Inno Setup 6/ISCC.exe}"

rm -rf "$STAGE" The-Loader-windows-x86_64-setup.exe
mkdir -p "$STAGE/bin" "$STAGE/lib" "$STAGE/share/glib-2.0" "$STAGE/share/icons"

export CGO_ENABLED=1 CC=gcc
go build -trimpath -ldflags "-H=windowsgui" -o "$STAGE/bin/the-loader.exe" ./cmd/the-loader
CGO_ENABLED=0 go build -trimpath -o "$STAGE/bin/the-loader-native-host.exe" ./cmd/the-loader-native-host

# GLib helper programs and the runtime data GTK looks for next to bin/.
cp "$PREFIX/bin/gdbus.exe" "$PREFIX"/bin/gspawn-win64-helper*.exe "$STAGE/bin/"
cp -r "$PREFIX/lib/gdk-pixbuf-2.0" "$STAGE/lib/"
cp -r "$PREFIX/share/glib-2.0/schemas" "$STAGE/share/glib-2.0/"
cp -r "$PREFIX/share/icons/Adwaita" "$PREFIX/share/icons/hicolor" "$STAGE/share/icons/"
find "$STAGE/lib" -name '*.a' -delete

# Copy every MSYS2 DLL that the programs and image loaders depend on.
find "$STAGE" \( -name '*.exe' -o -name '*.dll' \) -print0 | xargs -0 ldd | awk -v p="$PREFIX/bin/" 'index($3, p) == 1 { print $3 }' | sort -u | xargs -I{} cp {} "$STAGE/bin/"

magick assets/app-icon.png -define icon:auto-resize=256,64,48,32,16 "$STAGE/the-loader.ico"
cp packaging/windows/the_loader_firefox.json packaging/windows/the_loader_chrome.json "$STAGE/bin/"

MSYS2_ARG_CONV_EXCL='*' "$ISCC" packaging/windows/the-loader.iss
