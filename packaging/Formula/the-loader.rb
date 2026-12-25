require "json"

class TheLoader < Formula
  desc "A desktop download manager"
  homepage "https://github.com/omarSemgey/The-Loader"
  head "https://github.com/omarSemgey/The-Loader.git", branch: "main"
  license "MIT"

  depends_on arch: :arm64
  depends_on "go" => :build
  depends_on "pkgconf" => :build
  depends_on "gtk4"
  depends_on "gobject-introspection"
  depends_on "duti"

  CHROME_EXTENSION_ID = "lomogcnbihpppmmcgcnadefjhjojkekk"

  def install
    system "go", "build", "-trimpath", *std_go_args(output: bin/"the-loader"), "./cmd/the-loader"
    system "go", "build", "-trimpath", "-o", bin/"the-loader-native-host", "./cmd/the-loader-native-host"

    contents = prefix/"The Loader.app/Contents"
    macos = contents/"MacOS"
    resources = contents/"Resources"
    macos.mkpath
    resources.mkpath

    cp bin/"the-loader", macos/"the-loader-bin"
    chmod 0755, macos/"the-loader-bin"

    system "sips", "-z", "512", "512", "assets/app-icon.png", "--out", buildpath/"the-loader-icon.png"
    system "sips", "-s", "format", "icns", buildpath/"the-loader-icon.png", "--out", resources/"AppIcon.icns"

    (contents/"Info.plist").write <<~PLIST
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
        <key>NSHighResolutionCapable</key><true/>
        <key>CFBundleURLTypes</key>
        <array><dict>
          <key>CFBundleURLName</key><string>Magnet link</string>
          <key>CFBundleURLSchemes</key><array><string>magnet</string></array>
        </dict></array>
        <key>CFBundleDocumentTypes</key>
        <array><dict>
          <key>CFBundleTypeName</key><string>Torrent file</string>
          <key>CFBundleTypeRole</key><string>Viewer</string>
          <key>LSItemContentTypes</key><array><string>org.bittorrent.torrent</string></array>
        </dict></array>
        <key>UTImportedTypeDeclarations</key>
        <array><dict>
          <key>UTTypeIdentifier</key><string>org.bittorrent.torrent</string>
          <key>UTTypeConformsTo</key><array><string>public.data</string></array>
          <key>UTTypeTagSpecification</key>
          <dict><key>public.filename-extension</key><array><string>torrent</string></array></dict>
        </dict></array>
      </dict>
      </plist>
    PLIST

    (macos/"the-loader").write <<~LAUNCHER
      #!/bin/bash
      set -euo pipefail
      CONTENTS="$(cd "$(dirname "$0")/.." && pwd)"
      FRAMEWORKS="$CONTENTS/Frameworks"
      export DYLD_FALLBACK_LIBRARY_PATH="#{HOMEBREW_PREFIX}/lib:#{Formula["gtk4"].opt_lib}:#{Formula["glib"].opt_lib}:${DYLD_FALLBACK_LIBRARY_PATH:-}"
      export DYLD_FRAMEWORK_PATH="$FRAMEWORKS${DYLD_FRAMEWORK_PATH:+:$DYLD_FRAMEWORK_PATH}"
      exec "$CONTENTS/MacOS/the-loader-bin" "$@"
    LAUNCHER
    chmod 0755, macos/"the-loader"
  end

  def post_install
    host = (opt_bin/"the-loader-native-host").to_s
    firefox_dir = Pathname("#{Dir.home}/Library/Application Support/Mozilla/NativeMessagingHosts")
    chrome_dir = Pathname("#{Dir.home}/Library/Application Support/Google/Chrome/NativeMessagingHosts")
    chromium_dir = Pathname("#{Dir.home}/Library/Application Support/Chromium/NativeMessagingHosts")

    firefox_manifest = {
      name: "the_loader",
      description: "The-Loader native messaging host",
      path: host,
      type: "stdio",
      allowed_extensions: ["the-loader@example.local"],
    }
    chrome_manifest = {
      name: "the_loader",
      description: "The-Loader native messaging host",
      path: host,
      type: "stdio",
      allowed_origins: ["chrome-extension://#{CHROME_EXTENSION_ID}/"],
    }

    {
      firefox_dir => firefox_manifest,
      chrome_dir => chrome_manifest,
      chromium_dir => chrome_manifest,
    }.each do |directory, manifest|
      directory.mkpath
      path = directory/"the_loader.json"
      path.write(JSON.pretty_generate(manifest) + "\n")
      chmod 0644, path
    end

    system "duti", "-s", "com.theloader.app", "magnet"
  end

  def post_uninstall
    # Do not remove the manifests while an upgraded keg is already linked.
    return if (opt_bin/"the-loader-native-host").exist?

    [
      Pathname("#{Dir.home}/Library/Application Support/Mozilla/NativeMessagingHosts/the_loader.json"),
      Pathname("#{Dir.home}/Library/Application Support/Google/Chrome/NativeMessagingHosts/the_loader.json"),
      Pathname("#{Dir.home}/Library/Application Support/Chromium/NativeMessagingHosts/the_loader.json"),
    ].each { |path| path.unlink if path.exist? }
  end

  def caveats
    <<~EOS
      The Firefox and Chrome extensions are not installed by Homebrew.
      Download the-loader-firefox.xpi and the-loader-chrome.zip from the
      project's GitHub Releases and install them in their respective browsers.

      The native messaging host manifests are registered for your macOS user
      during installation.
    EOS
  end
end
