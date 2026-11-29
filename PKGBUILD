# Maintainer: Omar Semgey omar.semgey@gmail.com

pkgname=the-loader
pkgver=0.1.0
pkgrel=1
pkgdesc='A desktop download manager'
arch=('x86_64')
url='https://github.com/omarSemgey/The-Loader'
license=('MIT') 
depends=('gtk4' 'xdg-utils')
makedepends=('go' 'pkgconf' 'gobject-introspection')
optdepends=('gnome-keyring: stores cookies/auth headers of downloads (any Secret Service provider works)')
source=("$pkgname-$pkgver.tar.gz::$url/archive/refs/tags/v$pkgver.tar.gz")
sha256sums=('SKIP')

_srcdir="The-Loader-$pkgver"

prepare() {
  cd "$_srcdir"
  export GOPATH="$srcdir/gopath"
  export GOFLAGS='-modcacherw'
  go mod download
}

build() {
  cd "$_srcdir"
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
  cd "$_srcdir"

  install -Dm755 build/the-loader build/the-loader-native-host -t "$pkgdir/usr/bin/"

  install -Dm644 app-icon.png "$pkgdir/usr/share/icons/hicolor/512x512/apps/the-loader.png"
  install -Dm644 browser/extension/the-loader.xpi browser/extension/manifest.json -t "$pkgdir/usr/share/the-loader/"
  install -Dm644 LICENSE -t "$pkgdir/usr/share/licenses/$pkgname/"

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
Exec=the-loader
Icon=the-loader
Terminal=false
Categories=Network;FileTransfer;
StartupNotify=true
EOF
}
