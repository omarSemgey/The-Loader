# The Loader

A desktop download manager for Linux. It downloads files over several connections at once, has a built-in torrent client, takes over downloads from your browser, and picks up where it left off after a restart, a crash, or a dropped connection.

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
- **Accurate progress:** Speed, progress, and ETA reflect your selected files.
- **Persistent downloads:** Torrent metadata and progress survive application restarts.
- **Download-only mode:** No uploading or seeding.

### Browser Integration
- **Firefox support:** Automatically hand browser downloads over to The Loader.
- **Authenticated downloads:** Preserve cookies and request headers for downloads requiring authentication.
- **Automatic fallback:** If The Loader cannot handle a download, the browser continues downloading it.
- **Small file filtering:** Leave files smaller than 2 MiB in the browser.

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

- Linux (Wayland or X11)
- GTK4
- `xdg-utils` (for opening files and folders)
- A Secret Service provider such as GNOME Keyring, KeePassXC, or KWallet. This is only needed for downloads that carry cookies or authorization headers.
- To build from source: Go 1.26 or newer, GTK4 development files, `pkg-config`, and `gobject-introspection`

## Installation

### Nix

The repository includes a `flake.nix` that can be used to build The Loader or add it directly to your NixOS configuration.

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
inputs.the-loader.url = "github:omarSemgey/The-Loader";
```

Then add it to your system packages:

```nix
environment.systemPackages = [
  inputs.the-loader.packages.${pkgs.system}.default
];
```

Rebuild your system to install it:

```sh
sudo nixos-rebuild switch --flake /etc/nixos
```

The package also installs the desktop entry, browser extension, and Firefox native messaging host.

### Arch Linux

The repository includes a `PKGBUILD`:

```sh
git clone https://github.com/omarSemgey/The-Loader
cd The-Loader
makepkg -si
```

### From source

```sh
go build -o the-loader .
go build -o the-loader-native-host ./browser/native
```

## Browser setup

1. Install the extension from `share/the-loader/the-loader.xpi` (included in the Nix and Arch packages). If your browser refuses an unsigned extension, load it temporarily from `about:debugging`.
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

## Liscense

download it, use it, copy it, edit the code, fork it. idc