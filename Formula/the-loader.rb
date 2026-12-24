  depends_on "duti"

  def install
    system "go", "build", *std_go_args(output: bin/"the-loader"), "."
    system "go", "build", *std_go_args(output: bin/"the-loader-native-host"), "./browser/native"
    pkgshare.install "browser/extension/the-loader.xpi"
    (pkgshare/"the_loader.json").write <<~JSON
      {"name": "the_loader", "description": "The Loader", "path": "#{opt_bin}/the-loader-native-host", "type": "stdio", "allowed_extensions": ["the-loader@example.local"]}
    JSON

    contents = prefix/"The Loader.app/Contents"
    (contents/"MacOS").mkpath
    (contents/"Resources").mkpath
    cp bin/"the-loader", contents/"MacOS/the-loader"
    system "sips", "-z", "512", "512", "app-icon.png", "--out", buildpath/"icon.png"
    system "sips", "-s", "format", "icns", buildpath/"icon.png", "--out", contents/"Resources/AppIcon.icns"

    (contents/"Info.plist").write <<~XML
      <?xml version="1.0" encoding="UTF-8"?>
      <plist version="1.0">
      <dict>
        <key>CFBundleName</key><string>The Loader</string>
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
    XML
  end