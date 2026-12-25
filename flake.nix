{
  description = "The Loader";

  inputs = {
    nixpkgs-unstable.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs-unstable }:
    let
      system = "x86_64-linux";

      unstable = import nixpkgs-unstable {
        inherit system;
      };

      chromeExtensionId = "lomogcnbihpppmmcgcnadefjhjojkekk";

      the-loader = unstable.buildGoModule {
        pname = "the-loader";
        version = "0.1.0";

        src = ./.;
        vendorHash = "sha256-tHklfq4cRiXkncoPP3edpijEgRSh/FgXbpdzPBsUxMU=";

        nativeBuildInputs = [
          unstable.pkg-config
        ];

        buildInputs = [
          unstable.gtk4
          unstable.gobject-introspection
        ];

        buildPhase = ''
          runHook preBuild

          export CGO_ENABLED=1

          go build -o the-loader ./cmd/the-loader
          go build -o the-loader-native-host ./cmd/the-loader-native-host

          runHook postBuild
        '';

        installPhase = ''
          runHook preInstall

          mkdir -p $out/bin
          mkdir -p $out/share/applications
          mkdir -p $out/share/icons/hicolor/512x512/apps
          mkdir -p $out/share/the-loader
          mkdir -p $out/lib/mozilla/native-messaging-hosts
          mkdir -p $out/etc/opt/chrome/native-messaging-hosts
          mkdir -p $out/etc/chromium/native-messaging-hosts

          install -m755 the-loader $out/bin/the-loader
          install -m755 the-loader-native-host $out/bin/the-loader-native-host

          install -m644 ${./assets/app-icon.png} \
            $out/share/icons/hicolor/512x512/apps/the-loader.png

          install -m644 ${./internal/gui/assets/tray-icon.png} \
            $out/share/the-loader/tray-icon.png

          # Firefox native messaging host.
          cat > $out/lib/mozilla/native-messaging-hosts/the_loader.json <<EOF
          {
            "name": "the_loader",
            "description": "The-Loader native messaging host",
            "path": "$out/bin/the-loader-native-host",
            "type": "stdio",
            "allowed_extensions": [
              "the-loader@example.local"
            ]
          }
          EOF

          # Google Chrome native messaging host.
          cat > $out/etc/opt/chrome/native-messaging-hosts/the_loader.json <<EOF
          {
            "name": "the_loader",
            "description": "The-Loader native messaging host",
            "path": "$out/bin/the-loader-native-host",
            "type": "stdio",
            "allowed_origins": [
              "chrome-extension://${chromeExtensionId}/"
            ]
          }
          EOF

          # Chromium native messaging host.
          cat > $out/etc/chromium/native-messaging-hosts/the_loader.json <<EOF
          {
            "name": "the_loader",
            "description": "The-Loader native messaging host",
            "path": "$out/bin/the-loader-native-host",
            "type": "stdio",
            "allowed_origins": [
              "chrome-extension://${chromeExtensionId}/"
            ]
          }
          EOF

          cat > $out/share/applications/the-loader.desktop <<EOF
          [Desktop Entry]
          Type=Application
          Name=The Loader
          Comment=Download manager
          Exec=$out/bin/the-loader %u
          Icon=$out/share/icons/hicolor/512x512/apps/the-loader.png
          Terminal=false
          Categories=Network;FileTransfer;
          StartupNotify=true
          MimeType=x-scheme-handler/magnet;application/x-bittorrent;
          EOF

          runHook postInstall
        '';

        meta = {
          description = "A desktop download manager";
          homepage = "https://github.com/omarSemgey/The-Loader";
          license = unstable.lib.licenses.mit;
          platforms = [ "x86_64-linux" ];
          mainProgram = "the-loader";
        };
      };

    in {
      packages.${system} = {
        default = the-loader;
        the-loader = the-loader;
      };

      # Import this module in a NixOS configuration to register the native
      # messaging host with Firefox, Google Chrome, and Chromium.
      nixosModules.default = { ... }: {
        programs.firefox.nativeMessagingHosts.packages = [ the-loader ];

        environment.etc = {
          "opt/chrome/native-messaging-hosts/the_loader.json".source =
            "${the-loader}/etc/opt/chrome/native-messaging-hosts/the_loader.json";

          "chromium/native-messaging-hosts/the_loader.json".source =
            "${the-loader}/etc/chromium/native-messaging-hosts/the_loader.json";
        };
      };

      devShells.${system}.default = unstable.mkShell {
        packages = with unstable; [
          go
          pkg-config
          libGL
          wayland
          wayland-protocols
          libxkbcommon
          libx11
          libxcursor
          libxi
          libxinerama
          libxrandr
          libxxf86vm
          gtk4
          gobject-introspection
        ];
      };
    };
}
