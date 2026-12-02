<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/en-dark.webp">
    <source media="(prefers-color-scheme: light)" srcset=".github/banner/en-light.webp">
    <img src=".github/banner/en-light.webp" alt="Hando — Private file sharing across your local network" width="100%">
  </picture>
</p>

<h1 align="center">Hando</h1>

<p align="center">
  <strong>English</strong> |
  <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="Blog" src="https://img.shields.io/badge/Blog-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub Sponsors" src="https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  A native file sharing app built with <a href="https://github.com/nsgo-dev/nsgo">NSGo</a>: find nearby devices and send files, folders and messages across macOS, Windows, Linux, iOS and Android, without a server or an account. It speaks the LocalSend protocol, so it works with the official LocalSend apps.
</p>

<p align="center">
  <img src="assets/screenshots/macos-en.png" alt="Hando on macOS, with nearby devices">
</p>

<p align="center">
  <img src="assets/screenshots/ios-en.png" alt="Hando on iPhone" width="280">
  <img src="assets/screenshots/android-en.png" alt="Hando on Android" width="280">
</p>

## Features

- Speaks the LocalSend v2.2 protocol over mutual TLS, with plain HTTP for older setups.
- Finds devices by IPv4 multicast and falls back to scanning the local network.
- Sends files, folders and text messages, with per-file progress and cancellation.
- Receives after a review dialog, or accepts favorites automatically with Quick Save.
- Keeps favorites, transfer history, a receive PIN, checksum verification and a chosen receive folder.
- Shows a native sidebar layout on desktops and a tab bar on phones, in light and dark, in English and Simplified Chinese.

## Install

Download the package for your platform from [Releases](https://github.com/oneo-me/nsgo-hando/releases/latest):

- macOS: `.dmg`
- Windows: `-setup.exe`
- Linux: `.deb` or Arch `.pkg.tar.gz`
- Android: `.apk`
- iOS: `.ipa`, unsigned unless a signing profile is configured

## Getting started

1. Open Hando, or LocalSend, on two devices connected to the same Wi-Fi.
2. Choose a device under **Nearby devices**.
3. Pick files or a folder, or write a message, then press **Send**. On desktops, you can also drop files on a device.
4. Accept the transfer on the other device.

Received files go to `Downloads/Hando` on desktops, or the app's folder on phones. Change the folder, the device name, the port, encryption and the receive PIN in **Settings**. Devices with a star are favorites: they stay in the list while offline, and Quick Save accepts their transfers without asking.

## Development

Hando needs Go 1.26 or later. Apple targets need Xcode, and Android needs the Android SDK's platform-tools.

```sh
go tool nsgo dev                    # run on this machine
go tool nsgo test                   # headless tests
go tool nsgo build                  # build every target into dist/
go tool nsgo test -target macos     # run the tests in native windows
go tool nsgo dev -target ios_simulator
```

Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing the protocol or the app's state, and [AGENTS.md](AGENTS.md) for the working rules. User-visible changes go in [CHANGELOG.md](CHANGELOG.md).

To release, set `version` in `nsgo.yaml`, move `Unreleased` in `CHANGELOG.md` under that version and push the tag `v<version>`: CI builds every package on a Mac and publishes them as the tag's GitHub release, with that section as its notes. Installed copies update from the release's appcasts, signed by the secret half of `nsgo.yaml`'s `updates.key`, which the repository's `NSGO_UPDATES_KEY` secret holds; keep it in a password manager too, as no other key signs updates the installed copies accept.

The website in [website/](website/README.md) is an Astro site deployed to GitHub Pages; run `bun install && bun run dev` there to preview it at `/nsgo-hando/`.

## License

Hando is licensed under the [MIT License](LICENSE). It implements the [LocalSend protocol](https://github.com/localsend/protocol) and is not affiliated with the LocalSend project.

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in this project shall be licensed under the MIT license, without any additional terms or conditions.
