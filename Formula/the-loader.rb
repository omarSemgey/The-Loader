  def install
    system "go", "build", *std_go_args(output: bin/"the-loader"), "."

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
      </dict>
      </plist>
    XML
  end