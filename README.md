<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/en-dark.webp">
    <img src=".github/banner/en-light.webp" alt="Hando — Private file sharing across your local network" width="100%">
  </picture>
</p>

<p align="center">
  <strong>English</strong> |
  <a href="docs/readme/README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo-hando/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo-hando"></a>
  <a href="https://nsgo.dev/hando/docs/"><img alt="Docs" src="https://img.shields.io/badge/docs-nsgo.dev%2Fhando-0969da"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="Blog" src="https://img.shields.io/badge/Blog-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub Sponsors" src="https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  Send files, folders and messages to nearby devices on macOS, Windows, Linux, iOS and Android, with no server or account. Hando speaks the LocalSend protocol, so it works with the official LocalSend apps.
</p>

<p align="center">
  <img src="assets/screenshots/macos-en.png" alt="Hando on macOS, with nearby devices">
</p>

<p align="center">
  <img src="assets/screenshots/ios-en.png" alt="Hando on iPhone" width="280">
  <img src="assets/screenshots/android-en.png" alt="Hando on Android" width="280">
</p>

## Features

- Finds nearby devices on the local network, and works with LocalSend devices.
- Sends files, folders and text messages, also by dropping them from other apps on desktops.
- Encrypts transfers with mutual TLS pinned to the chosen device, with plain HTTP for older setups.
- Asks before receiving, or accepts favorites at once with Quick Save.
- Verifies checksums and keeps a receive PIN, a chosen receive folder and transfer history.
- Fits desktops and phones, in light and dark, in English and Simplified Chinese.

## Install

Download the package for your device from the [latest release](https://github.com/nsgo-dev/nsgo-hando/releases/latest): a `.dmg` for macOS, a `-setup.exe` for Windows, a `.deb`, Arch package or AppImage for Linux, an `.apk` for Android or an unsigned `.ipa` for iOS. Or install it from a terminal:

```sh
# macOS and Linux
curl -fsSL https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.sh | sh
```

```powershell
# Windows (PowerShell)
irm https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.ps1 | iex
```

## Getting started

1. Open Hando, or LocalSend, on two devices connected to the same Wi-Fi.
2. Choose a device under **Nearby devices**.
3. Pick files or a folder, or write a message, then press **Send**.
4. Accept the transfer on the other device.

The [user guide](https://nsgo.dev/hando/docs/) covers installing on each platform, updates, settings, troubleshooting, LocalSend compatibility and privacy.

## Development

Hando needs Go 1.26 or later. Apple targets need Xcode, and Android needs the Android SDK's platform-tools.

```sh
go tool nsgo dev                    # run on this machine
go tool nsgo test                   # headless tests
go tool nsgo build                  # build every target into dist/
go tool nsgo test -target macos     # run the tests in native windows
go tool nsgo dev -target ios_simulator
```

Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing the protocol or the app's state, and [AGENTS.md](AGENTS.md) for the working rules. The user guide lives in [docs/public/](docs/public/) and is published with the [nsgo.dev](https://github.com/nsgo-dev/nsgo-website) site.

To release, set `version` in `nsgo.yaml`, move `Unreleased` in `CHANGELOG.md` under that version and push the tag `v<version>`. CI builds every package on a Mac and publishes them as the tag's GitHub release, with that section as its notes.

Installed copies only accept updates signed by the secret half of `updates.key` in `nsgo.yaml`. The repository's `NSGO_UPDATES_KEY` secret holds it; keep a copy in a password manager too.

## License

Hando is licensed under the [MIT License](LICENSE). It implements the [LocalSend protocol](https://github.com/localsend/protocol) and is not affiliated with the LocalSend project.

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in this project shall be licensed under the MIT license, without any additional terms or conditions.
