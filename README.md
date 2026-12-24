# The Loader

![The Loader screenshot](screenshot.png)

A desktop download manager for Linux & macOS. It downloads files over several connections at once, has a built-in torrent client, takes over downloads from your browser, and picks up where it left off after a restart, a crash, or a dropped connection.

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

### Browser Integration (Linux only)
- **Firefox support:** Automatically hand browser downloads over to The Loader.
- **Authenticated downloads:** Preserve cookies and request headers for downloads requiring authentication.
- **Automatic fallback:** If The Loader cannot handle a download, the browser continues downloading it.

### Speed Control
- **Speed profiles:** Create and switch between custom speed limits.
- **Shared limits:** Profiles apply to both HTTP downloads and torrents.

### Desktop Experience
- **Native GTK4 interface:** Monitor progress, speed, and ETA.
- **System tray:** Hide the window without stopping downloads.
- **Desktop notifications:** Get notified when downloads are added, completed, or fail.
- **Single instance:** Reopening the application focuses the existing window.
- **Matugen theming:** Automatically adapt the interface to your desktop colors.
- **Configurable settings:** Adjust download behavior through the settings page.

## Requirements

- Linux
- GTK4
- `xdg-utils` (for opening files and folders)
- A Secret Service provider such as GNOME Keyring, KeePassXC, or KWallet. This is only needed for downloads that carry cookies or authorization headers.
- To build from source: Go 1.26 or newer, GTK4 development files, `pkg-config`, and `gobject-introspection`

On macOS you only need Homebrew, which installs the other dependencies.

## Installation

### Nix

The repository includes a Nix flake, allowing you to install The Loader directly, build it locally, or add it to your NixOS configuration.

**Install directly using Nix:**

```sh
nix profile install github:omarsemgey/The-Loader
```

Launch The Loader:

```sh
the-loader
```

Update to the latest version:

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

Add The Loader as a flake input in your system's `flake.nix`:

```nix
inputs.the-loader.url = "github:omarsemgey/The-Loader";
```

Then add it to your system packages:

```nix
environment.systemPackages = [
  inputs.the-loader.packages.${pkgs.stdenv.hostPlatform.system}.default
];
```

Rebuild your system to install it:

```sh
sudo nixos-rebuild switch --flake /etc/nixos
```

The package includes the desktop entry, application icon, browser extension, and Firefox native messaging host.

### Arch Linux

Prebuilt Arch Linux packages are available on [GitHub Releases](https://github.com/omarSemgey/The-Loader/releases/latest).

1. Download the `.pkg.tar.zst` package from the latest release.
2. Open a terminal in the directory containing the downloaded package.
3. Install it using Pacman:

```sh
sudo pacman -U ./the-loader-git-*.pkg.tar.zst
```

Launch The Loader from your app launcher  or run:

```sh
the-loader
```

The package includes the desktop entry, icon, Firefox extension, and native messaging host. Pacman automatically handles the required runtime dependencies.

### macOS

Install [Homebrew](https://brew.sh), then run:

```bash
brew tap omarSemgey/the-loader https://github.com/omarSemgey/The-Loader
brew install --HEAD omarSemgey/the-loader/the-loader
cp -R "$(brew --prefix the-loader)/The Loader.app" /Applications/
```

The first install builds from source, so it can take a while.

To update:

```bash
brew update
brew upgrade --fetch-HEAD the-loader
rm -rf "/Applications/The Loader.app"
cp -R "$(brew --prefix the-loader)/The Loader.app" /Applications/
```

The macOS version has no browser extension, cookie-based downloads or menu bar icon. Closing the window minimizes it; press Cmd+Q to quit.

### From source

```sh
go build -o the-loader .
go build -o the-loader-native-host ./browser/native
```

## Browser setup

1. Install the extension from `share/the-loader/the-loader.xpi`.
2. Make sure the native messaging host is registered. The packages install `the_loader.json` for you. For a manual install, place a manifest named `the_loader` where your browser looks for native messaging hosts, pointing at the `the-loader-native-host` binary and allowing the extension ID `the-loader@example.local`.
3. Keep The Loader running (the tray is fine). Downloads you start in the browser are now sent to it.

## Usage

### Command line

```sh
the-loader [--minimized] [magnet-link]
```

## Theming

The Loader reads `~/.config/gtk-4.0/colors.css`, the file Matugen generates, and reloads it whenever it changes. If the file is missing, a built-in monochrome palette is used instead.

A Matugen template is provided in `extras/matugen-template`. Configure Matugen to generate the file at `~/.config/gtk-4.0/colors.css` using this template.

## License

The Loader is licensed under the MIT License. See [LICENSE](LICENSE) for details.