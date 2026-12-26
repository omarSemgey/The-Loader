# The Loader

![The Loader screenshot](assets/screenshot.png)

A desktop download manager for Linux, macOS and Windows. It downloads files over multiple connections, includes a built-in torrent client, intercepts browser downloads, and resumes interrupted downloads after restarts, crashes, or network interruptions.

Built with Go and GTK4.

## Features

### HTTP/HTTPS Downloads
- **Multi-connection downloads:** Split files into parallel parts for faster downloads.
- **Pause and resume:** Downloads survive restarts, crashes, and network interruptions.
- **Reliable downloads:** Automatic retries, sequential fallback, and safe resuming when files change on the server.
- **Download queue:** Control how many downloads run simultaneously.
- **Download management:** Fix expired links, handle existing files, and resume interrupted downloads.

### Built-in Torrent Client
- **Magnet and `.torrent` support:** Add torrents directly or open magnet links from your browser.
- **File selection:** Choose individual files or entire folders before downloading.
- **Persistent downloads:** Torrent metadata and progress survive application restarts.
- **Download-only mode:** No uploading or seeding.

### Browser Integration
- **Firefox, Chrome, and Chromium support:** Automatically hand browser downloads over to The Loader.
- **Authenticated downloads:** Preserve cookies and request headers for downloads requiring authentication.
- **Automatic fallback:** If The Loader cannot handle a download, the browser continues downloading it.

### Speed Control
- **Speed profiles:** Create and switch between custom speed limits.
- **Shared limits:** Profiles apply to both HTTP downloads and torrents.

### Desktop Experience
- **Native GTK4 interface:** Monitor progress, speed, and ETA.
- **System tray (Linux and Windows):** Hide the window without stopping downloads.
- **Desktop notifications:** Get notified when downloads are added, completed, or fail.
- **Single instance:** Reopening the application focuses the existing window.
- **Matugen theming:** Automatically adapt the interface to your desktop colors.
- **Configurable settings:** Adjust download behavior through the settings page.

## Requirements

### Linux
- GTK4
- `xdg-utils` for opening files and folders
- A Secret Service provider such as GNOME Keyring, KeePassXC, or KWallet. Only required for downloads that use cookies or authorization headers.

### macOS
- macOS 13 or later.

### Windows
- 64-bit Windows 10 (version 1803 or later) or Windows 11.

### Building from source
- Go 1.26 or newer
- GTK4 development files
- `pkg-config`
- `gobject-introspection`

On macOS, Homebrew can install the required build dependencies. On Windows, use [MSYS2](https://www.msys2.org) (UCRT64 environment).

## Installation

### Nix

The repository includes a Nix flake for installing The Loader, building it locally, or integrating it into a NixOS configuration.

**Install directly using Nix:**

```sh
nix profile install github:omarSemgey/The-Loader
```

Launch:

```sh
the-loader
```

Update:

```sh
nix profile upgrade the-loader
```

**Build and run locally:**

```sh
git clone https://github.com/omarSemgey/The-Loader
cd The-Loader
nix build
./result/bin/the-loader
```

**Install through your NixOS configuration:**

Add The Loader as a flake input:

```nix
inputs.the-loader.url = "github:omarSemgey/The-Loader";
```

Add the package to your system packages:

```nix
environment.systemPackages = [
  inputs.the-loader.packages.${pkgs.stdenv.hostPlatform.system}.default
];
```

Import the NixOS module to register the browser native messaging hosts:

```nix
imports = [
  inputs.the-loader.nixosModules.default
];
```

Rebuild:

```sh
sudo nixos-rebuild switch --flake /etc/nixos
```

The package provides the application, desktop entry, icon, and native messaging host. Browser extensions must be installed separately.

### Arch Linux

Prebuilt Arch Linux packages are available on [GitHub Releases](https://github.com/omarSemgey/The-Loader/releases/latest).

**Installation:**

1. Download the `.pkg.tar.zst` package from the latest release.
2. Open a terminal in the directory containing the downloaded package.
3. Install it using Pacman:

```sh
sudo pacman -U ./the-loader-*.pkg.tar.zst
```

Launch The Loader from your application launcher or run:

```sh
the-loader
```

**Updating:**

Download the latest package and install it using the same command:

```sh
sudo pacman -U ./the-loader-*.pkg.tar.zst
```

Pacman automatically upgrades the existing installation while preserving application data and configuration.

The package installs the desktop entry, icon, and native messaging host. Runtime dependencies are handled by Pacman.

### macOS

Download the appropriate DMG from [GitHub Releases](https://github.com/omarSemgey/The-Loader/releases/latest):

**Installation:**

Open the downloaded DMG and drag **The Loader.app** into **Applications**.

The DMG includes the GTK runtime, so no Homebrew installation or manual compilation is required.

**Updating:**

Download the latest DMG for your architecture, open it, and drag the new application into Applications, replacing the existing version.

**Notes:**
- Requires macOS 13 or later.
- The application is not Developer ID signed or notarized. On first launch, you may need to Control-click the application, select Open, and confirm.

### Homebrew

The Homebrew formula is available in the repository.

```sh
brew install ./packaging/Formula/the-loader.rb
```

Homebrew installs the required dependencies and builds The Loader locally.

### Windows

Download `The-Loader-windows-x86_64-setup.exe` from [GitHub Releases](https://github.com/omarSemgey/The-Loader/releases/latest) and run it. It installs for the current user, so no administrator rights are needed.

The installer includes the GTK runtime, registers the native messaging host for Firefox, Chrome and Chromium, and opens `magnet:` links with The Loader.

**Updating:** Quit The Loader, then run the latest installer.

**Notes:**
- The installer is not code signed, so SmartScreen may warn you. Select **More info**, then **Run anyway**.
- Closing the window keeps The Loader running in the system tray. Right-click the tray icon to quit.
- `.torrent` files are not associated with the app. Drag them onto the window instead.

### From source

```sh
git clone https://github.com/omarSemgey/The-Loader
cd The-Loader

go build -o the-loader ./cmd/the-loader
go build -o the-loader-native-host ./cmd/the-loader-native-host
```
## Browser Setup

Browser extensions are distributed separately from the desktop application.

- **Firefox:** Available through [Firefox Add-ons](https://addons.mozilla.org/en-US/firefox/addon/the-loader/). A standalone `.xpi` is also available on [GitHub Releases](https://github.com/omarSemgey/The-Loader/releases/latest).
- **Chrome and Chromium:** Available on [GitHub Releases](https://github.com/omarSemgey/The-Loader/releases/latest).

### Firefox

**Recommended installation:**

Install The-Loader directly from [Firefox Add-ons](https://addons.mozilla.org/en-US/firefox/addon/the-loader/).

Firefox handles installation and future extension updates automatically.

**Manual installation:**

1. Download `the-loader-firefox.xpi` from the latest [GitHub Release](https://github.com/omarSemgey/The-Loader/releases/latest).
2. Open `about:addons` in Firefox.
3. Open the extensions menu and select **Install Add-on From File**.
4. Select the downloaded XPI.

### Chrome and Chromium

1. Download `the-loader-chrome.zip` from the latest [GitHub Release](https://github.com/omarSemgey/The-Loader/releases/latest).
2. Extract the ZIP to a permanent directory. Do not delete or move this directory afterward.
3. Open `chrome://extensions`.
4. Enable **Developer mode**.
5. Select **Load unpacked** and choose the extracted extension directory.

### Native Messaging Host

The native messaging host allows the browser extension to communicate with The-Loader.

Platform packages register the native messaging host automatically:

- **NixOS:** Import the provided NixOS module.
- **Arch Linux:** Installed by the package.
- **macOS:** Registered when The-Loader starts.
- **Windows:** Registered by the installer.

For manual installations, register a native messaging manifest pointing to the `the-loader-native-host` executable. The manifest must allow the corresponding browser extension ID.

Once the extension and native host are installed, keep The-Loader running (on Linux and Windows it can stay in the system tray). Browser downloads will be handed over automatically.

## Usage

### Command line

```sh
the-loader [--minimized] [magnet-link]
```

## Theming

The Loader reads its colors from a file generated by Matugen, and reloads it whenever it changes.

| OS | Theme file |
|---|---|
| Linux | `~/.local/share/the-loader/the-loader.css` (or `$XDG_DATA_HOME/the-loader/the-loader.css` if set) |
| macOS | `~/Library/Application Support/the-loader/the-loader.css` |
| Windows | `%LOCALAPPDATA%\the-loader\the-loader.css` |

If the file is missing, a built-in monochrome palette is used instead.

A Matugen template is provided in `extras/matugen-template`. Configure Matugen to use this template and write its output to the path for your OS.

## Project structure

| Folder | Contents |
|---|---|
| `cmd/` | Entry points: the app and the native messaging host |
| `internal/` | The application code |
| `extension/` | Firefox and Chrome extensions |
| `assets/` | App icon and screenshot |
| `extras/` | Matugen template |
| `integration/` | Integration tests |
| `packaging/` | PKGBUILD, Homebrew formula, Windows installer and build scripts |

The `build-arch`, `build-macos`, `build-windows` and `build-extensions` targets in `Makeppfile` need [makepp](https://makepp.sourceforge.net/), for example `makepp build-extensions`. Run `build-windows` in an MSYS2 UCRT64 shell with Inno Setup 6 installed.

## License

The Loader is licensed under the MIT License. See [LICENSE](LICENSE) for details.