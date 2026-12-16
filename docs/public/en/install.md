---
title: Install
description: Download Hando for macOS, Windows, Linux, Android or iOS, or install it from a terminal.
group: Get started
order: 2
---

Download the package for your device from the [latest release](https://github.com/nsgo-dev/nsgo-hando/releases/latest).

| System | Package | Processors |
| --- | --- | --- |
| macOS | `.dmg` disk image | Apple silicon (`arm64`), Intel (`x64`) |
| Windows | `-setup.exe` installer | `arm64`, `x64` |
| Linux | `.deb`, Arch `.pkg.tar.gz` or `.AppImage` | `arm64`, `x64` |
| Android | `.apk` | `arm64` |
| iOS | `.ipa` | — |

Each package has a `.sha256` file beside it for checking the download.

## Install from a terminal

The release's scripts pick the package for your processor, check its checksum and install it.

```sh
# macOS and Linux
curl -fsSL https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.sh | sh
```

```powershell
# Windows (PowerShell)
irm https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.ps1 | iex
```

- On macOS, the script copies Hando into `/Applications`, or `~/Applications` when that is not writable.
- On Linux, it installs the Arch package with `pacman`, or the Debian package with `apt-get` or `dpkg`. Other distributions can use the AppImage.
- On Windows, it runs the installer silently.

## Phones

- **Android**: open the `.apk` on the phone and allow your browser or file manager to install apps when Android asks.
- **iOS**: the release's `.ipa` is not signed. Sign it with your own Apple developer profile, then install it.

## First launch

On macOS and iOS, the system asks whether Hando may find devices on your local network. Allow it, or Hando cannot discover or reach other devices. You can change this later under **Privacy & Security** › **Local Network** in the system settings.

## Updates

Installed copies update from the GitHub releases. On macOS and Windows they update themselves; on Linux and Android, Hando offers the new version. To check at once, choose **Check for Updates…** under **About** in Settings, or in the **Hando** menu on macOS.
