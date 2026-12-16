---
title: 安装
description: 下载 macOS、Windows、Linux、Android 或 iOS 版 Hando，或在终端中安装。
group: 开始使用
order: 2
---

从[最新版本](https://github.com/nsgo-dev/nsgo-hando/releases/latest)下载适合你设备的安装包。

| 系统 | 安装包 | 处理器 |
| --- | --- | --- |
| macOS | `.dmg` 磁盘映像 | Apple 芯片（`arm64`）、Intel（`x64`） |
| Windows | `-setup.exe` 安装程序 | `arm64`、`x64` |
| Linux | `.deb`、Arch `.pkg.tar.gz` 或 `.AppImage` | `arm64`、`x64` |
| Android | `.apk` | `arm64` |
| iOS | `.ipa` | — |

每个安装包旁边都有一个 `.sha256` 文件，可用来校验下载的文件。

## 在终端中安装

发布附带的脚本会按你的处理器选择安装包，校验其校验和并完成安装。

```sh
# macOS 和 Linux
curl -fsSL https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.sh | sh
```

```powershell
# Windows（PowerShell）
irm https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.ps1 | iex
```

- 在 macOS 上，脚本把 Hando 复制到 `/Applications`；该目录不可写时复制到 `~/Applications`。
- 在 Linux 上，脚本用 `pacman` 安装 Arch 包，或用 `apt-get` 或 `dpkg` 安装 Debian 包。其他发行版可以使用 AppImage。
- 在 Windows 上，脚本静默运行安装程序。

## 手机

- **Android**：在手机上打开 `.apk`，Android 询问时，允许浏览器或文件管理器安装应用。
- **iOS**：发布中的 `.ipa` 未签名。先用你自己的 Apple 开发者描述文件签名，再安装。

## 首次启动

在 macOS 和 iOS 上，系统会询问是否允许 Hando 查找本地网络上的设备。请允许，否则 Hando 无法发现或连接其他设备。之后可以在系统设置的 **隐私与安全性** › **本地网络** 中修改。

## 更新

已安装的 Hando 从 GitHub 发布页更新。在 macOS 和 Windows 上自动更新；在 Linux 和 Android 上，Hando 会提示新版本。想立即检查，可在设置的 **关于** 中或 macOS 的 **Hando** 菜单中选择 **检查更新…**。
