class TheLoader < Formula
  desc "Download manager with a built-in torrent client"
  homepage "https://github.com/omarSemgey/The-Loader"
  license "MIT"
  head "https://github.com/omarSemgey/The-Loader.git", branch: "main"

  depends_on "go" => :build
  depends_on "pkgconf" => :build
  depends_on "gobject-introspection"
  depends_on "gtk4"

  def install
    system "go", "build", *std_go_args(output: bin/"the-loader"), "."
  end
end