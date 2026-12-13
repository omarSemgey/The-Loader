
# Maintainer: Omar Semgey omar.semgey@gmail.com

pkgname=the-loader
pkgver=r0.0000000
pkgrel=1
pkgdesc='A desktop download manager'
options=(!debug)
arch=('x86_64')
url='https://github.com/omarSemgey/The-Loader'
license=('custom')
depends=('gtk4' 'xdg-utils')
makedepends=('git' 'go' 'pkgconf' 'gobject-introspection')
optdepends=('gnome-keyring: stores cookies/auth headers of downloads (any Secret Service provider works)')
provides=('the-loader')
conflicts=('the-loader')
source=("$pkgname::git+$url.git${_commit:+#commit=$_commit}")
sha256sums=('SKIP')

pkgver() {
    cd "$pkgname"

    local version

    if version="$(git describe --tags --exact-match 2>/dev/null)"; then
        printf '%s\n' "${version#v}"
    else
        printf 'r%s.%s\n' "$(git rev-list --count HEAD)" "$(git rev-parse --short HEAD)"
    fi
}

prepare() {
    cd "$pkgname"
    export GOPATH="$srcdir/gopath"
    export GOFLAGS='-modcacherw'
    go mod download
}

build() {
    cd "$pkgname"
    export GOPATH="$srcdir/gopath"
    export CGO_ENABLED=1
    export CGO_CPPFLAGS="${CPPFLAGS}"
    export CGO_CFLAGS="${CFLAGS}"
    export CGO_CXXFLAGS="${CXXFLAGS}"
    export CGO_LDFLAGS="${LDFLAGS}"
    export GOFLAGS='-buildmode=pie -trimpath -mod=readonly -modcacherw'

    go build -o build/the-loader .
    go build -o build/the-loader-native-host ./browser/native
}

package() {
    cd "$pkgname"

    install -Dm755 build/the-loader build/the-loader-native-host -t "$pkgdir/usr/bin/"

    install -Dm644 app-icon.png "$pkgdir/usr/share/icons/hicolor/512x512/apps/the-loader.png"
    install -Dm644 browser/extension/the-loader.xpi browser/extension/manifest.json -t "$pkgdir/usr/share/the-loader/"

    install -Dm644 /dev/stdin "$pkgdir/usr/lib/mozilla/native-messaging-hosts/the_loader.json" <<EOF
{
  "name": "the_loader",
  "description": "The-Loader native messaging host",
  "path": "/usr/bin/the-loader-native-host",
  "type": "stdio",
  "allowed_extensions": ["the-loader@example.local"]
}
EOF

    install -Dm644 /dev/stdin "$pkgdir/usr/share/applications/the-loader.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=The Loader
Comment=Download manager
Exec=the-loader %u
Icon=the-loader
Terminal=false
Categories=Network;FileTransfer;
StartupNotify=true
MimeType=x-scheme-handler/magnet;application/x-bittorrent;
EOF
}
