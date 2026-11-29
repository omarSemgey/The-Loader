#!/usr/bin/env bash
set -euo pipefail

HOME_DIR="${HOME:?HOME is not set}"

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RELEASE_DIR="$PROJECT_ROOT/release"

BIN_DIR="$HOME_DIR/.local/bin"

DATA_HOME="${XDG_DATA_HOME:-$HOME_DIR/.local/share}"
if [[ ! "$DATA_HOME" = /* ]]; then
    DATA_HOME="$HOME_DIR/.local/share"
fi

APP_DIR="$DATA_HOME/the-loader"
NATIVE_HOST_DIR="$HOME_DIR/.mozilla/native-messaging-hosts"

if [[ ! -f "$RELEASE_DIR/bin/the-loader" ||
      ! -f "$RELEASE_DIR/bin/the-loader-native-host" ||
      ! -f "$RELEASE_DIR/share/the-loader/the-loader.xpi" ]]; then
    echo "Release files are missing. Run ./build/build.sh first."
    exit 1
fi

echo "Creating installation directories..."

mkdir -p "$BIN_DIR"
mkdir -p "$APP_DIR"
mkdir -p "$NATIVE_HOST_DIR"

echo "Installing executables..."

install -m 755 "$RELEASE_DIR/bin/the-loader" "$BIN_DIR/the-loader"
install -m 755 "$RELEASE_DIR/bin/the-loader-native-host" "$BIN_DIR/the-loader-native-host"

echo "Installing Firefox extension..."

install -m 644 \
    "$RELEASE_DIR/share/the-loader/the-loader.xpi" \
    "$APP_DIR/the-loader.xpi"

json_escape() {
    local value="${1//\\/\\\\}"
    value="${value//\"/\\\"}"
    value="${value//$'\n'/\\n}"
    printf '%s' "$value"
}

NATIVE_HOST_PATH="$BIN_DIR/the-loader-native-host"
ESCAPED_NATIVE_HOST_PATH="$(json_escape "$NATIVE_HOST_PATH")"

echo "Registering Firefox native messaging host..."

cat > "$NATIVE_HOST_DIR/the_loader.json" <<EOF
{
    "name": "the_loader",
    "description": "The-Loader native messaging host",
    "path": "$ESCAPED_NATIVE_HOST_PATH",
    "type": "stdio",
    "allowed_extensions": [
        "the-loader@example.local"
    ]
}
EOF

echo
echo "The-Loader has been installed!"
echo
echo "Executable: $BIN_DIR/the-loader"
echo "Extension:  $APP_DIR/the-loader.xpi"
echo
echo "Install the Firefox extension manually from:"
echo "$APP_DIR/the-loader.xpi"
