#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd -- "$SCRIPT_DIR/../.." && pwd)"

COMMIT="${COMMIT:-${GITHUB_SHA:-}}"
WORKSPACE="${GITHUB_WORKSPACE:-$ROOT_DIR}"

if [[ -z "$COMMIT" ]]; then
    echo "Error: COMMIT or GITHUB_SHA must be set"
    exit 1
fi

docker run --rm \
    -e "_commit=${COMMIT}"  \
    -v "${WORKSPACE}:/workspace" \
    archlinux:latest \
    bash -euo pipefail -c '
        pacman -Syu --noconfirm --needed \
            base-devel \
            git \
            go \
            gtk4 \
            xdg-utils \
            pkgconf \
            gobject-introspection

        useradd -m builder
        mkdir -p /build
        cp -a /workspace/. /build/
        chown -R builder:builder /build

        su builder -c \
            "cd /build/packaging && env _commit=${_commit} makepkg --cleanbuild --clean --nodeps --noconfirm"

        package="$(find /build/packaging -maxdepth 1 -type f \
            -name "the-loader-*.pkg.tar.zst" \
            ! -name "*-debug-*" -print -quit)"

        if [[ -z "$package" ]]; then
            echo "::error::No normal Arch package found"
            exit 1
        fi

        install -m 644 "$package" /workspace/the-loader.pkg.tar.zst
    '