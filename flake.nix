
{
  description = "The Loader";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";

  outputs = { self, nixpkgs }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };

      the-loader = pkgs.buildGoModule {
        pname = "the-loader";
        version = "0.1.0";

        src = pkgs.lib.cleanSourceWith {
          src = ./.;
          filter = path: type:
            let
              baseName = builtins.baseNameOf path;
            in
              baseName == "vendor" || pkgs.lib.cleanSourceFilter path type;
        };

        vendorHash = null;

        nativeBuildInputs = [
          pkgs.pkg-config
        ];

        buildInputs = [
          pkgs.gtk4
          pkgs.gobject-introspection
        ];

        buildPhase = ''
          runHook preBuild

          export CGO_ENABLED=1

          go build -o the-loader .
          go build -o the-loader-native-host ./browser/native

          runHook postBuild
        '';

        installPhase = ''
          runHook preInstall

          mkdir -p $out/bin
          mkdir -p $out/share/applications
          mkdir -p $out/share/icons/hicolor/512x512/apps
          mkdir -p $out/share/the-loader
          mkdir -p $out/lib/mozilla/native-messaging-hosts

          install -m755 the-loader $out/bin/the-loader
          install -m755 the-loader-native-host $out/bin/the-loader-native-host

          install -m644 ${./app-icon.png} \
            $out/share/icons/hicolor/512x512/apps/the-loader.png

          install -m644 ${./gui/assets/tray-icon.png} \
            $out/share/the-loader/tray-icon.png

          install -m644 ${./browser/extension/the-loader.xpi} \
            $out/share/the-loader/the-loader.xpi

          install -m644 ${./browser/extension/manifest.json} \
            $out/share/the-loader/manifest.json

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

          cat > $out/share/applications/the-loader.desktop <<EOF
          [Desktop Entry]
          Type=Application
          Name=The Loader
          Comment=Download manager
          Exec=$out/bin/the-loader
          Icon=$out/share/icons/hicolor/512x512/apps/the-loader.png
          Terminal=false
          Categories=Network;FileTransfer;
          StartupNotify=true
          EOF

          runHook postInstall
        '';

        meta = {
          description = "A desktop download manager";
          homepage = "https://github.com/omarSemgey/The-Loader";
          platforms = [ "x86_64-linux" ];
          mainProgram = "the-loader";
        };
      };

    in {
      packages.${system} = {
        default = the-loader;
        the-loader = the-loader;
      };

      devShells.${system}.default = pkgs.mkShell {
        packages = with pkgs; [
          go
          pkg-config
          libGL
          wayland
          wayland-protocols
          libxkbcommon
          xorg.libX11
          xorg.libXcursor
          xorg.libXi
          xorg.libXinerama
          xorg.libXrandr
          xorg.libXxf86vm
          gtk4
          gobject-introspection
        ];
      };
    };
}
