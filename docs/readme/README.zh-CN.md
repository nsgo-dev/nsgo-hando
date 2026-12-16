<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/zh-dark.webp">
    <img src="../../.github/banner/zh-light.webp" alt="Hando — 局域网内的跨平台私密文件互传" width="100%">
  </picture>
</p>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo-hando/releases/latest"><img alt="版本" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo-hando"></a>
  <a href="https://nsgo.dev/zh/hando/docs/"><img alt="文档" src="https://img.shields.io/badge/%E6%96%87%E6%A1%A3-nsgo.dev%2Fhando-0969da"></a>
  <a href="../../LICENSE"><img alt="许可证" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="博客" src="https://img.shields.io/badge/%E5%8D%9A%E5%AE%A2-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub 赞助" src="https://img.shields.io/badge/GitHub%20%E8%B5%9E%E5%8A%A9-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  在 macOS、Windows、Linux、iOS 和 Android 之间向附近设备发送文件、文件夹和消息，不需要服务器或账号。Hando 使用 LocalSend 协议，可与官方 LocalSend 应用互传。
</p>

<p align="center">
  <img src="../../assets/screenshots/macos-zh-Hans.png" alt="macOS 上的 Hando，附近有几台设备">
</p>

<p align="center">
  <img src="../../assets/screenshots/ios-zh-Hans.png" alt="iPhone 上的 Hando" width="280">
  <img src="../../assets/screenshots/android-zh-Hans.png" alt="Android 上的 Hando" width="280">
</p>

## 功能

- 在局域网中发现附近设备，并能与 LocalSend 设备互传。
- 发送文件、文件夹和文字消息，桌面端也可以从其他应用拖入。
- 使用绑定所选设备的双向 TLS 加密传输，也可用普通 HTTP 兼容旧设置。
- 接收前先询问，或通过快速保存直接接收收藏设备的传输。
- 校验文件，并提供接收 PIN、自定义接收文件夹和传输历史。
- 适配桌面和手机，支持浅色和深色，以及英文和简体中文。

## 安装

从[最新版本](https://github.com/nsgo-dev/nsgo-hando/releases/latest)下载适合你设备的安装包：macOS 用 `.dmg`，Windows 用 `-setup.exe`，Linux 用 `.deb`、Arch 包或 AppImage，Android 用 `.apk`，iOS 用未签名的 `.ipa`。也可以在终端中安装：

```sh
# macOS 和 Linux
curl -fsSL https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.sh | sh
```

```powershell
# Windows（PowerShell）
irm https://github.com/nsgo-dev/nsgo-hando/releases/latest/download/install.ps1 | iex
```

## 开始使用

1. 在两台连接同一 Wi-Fi 的设备上打开 Hando 或 LocalSend。
2. 在 **附近设备** 中选择一台设备。
3. 选择文件或文件夹，或写一条消息，然后按 **发送**。
4. 在另一台设备上接收传输。

[用户指南](https://nsgo.dev/zh/hando/docs/)介绍了各平台的安装、更新、设置、故障排查、LocalSend 兼容性和隐私。

## 开发

Hando 需要 Go 1.26 或更高版本。Apple 平台需要 Xcode，Android 需要 Android SDK 的 platform-tools。

```sh
go tool nsgo dev                    # 在本机运行
go tool nsgo test                   # 无头测试
go tool nsgo build                  # 构建全部目标到 dist/
go tool nsgo test -target macos     # 在原生窗口中运行测试
go tool nsgo dev -target ios_simulator
```

修改协议或应用状态前请阅读 [ARCHITECTURE.md](../../ARCHITECTURE.md)，工作规则见 [AGENTS.md](../../AGENTS.md)。用户指南位于 [docs/public/](../public/)，随 [nsgo.dev](https://github.com/nsgo-dev/nsgo-website) 网站发布。

发布时修改 `nsgo.yaml` 的 `version`，把 `CHANGELOG.md` 的 `Unreleased` 移到该版本下，再推送标签 `v<version>`。CI 在 Mac 上构建所有安装包，发布为该标签的 GitHub Release，并以该章节作为更新说明。

已安装的应用只接受由 `nsgo.yaml` 中 `updates.key` 对应私钥签名的更新。私钥保存在仓库的 `NSGO_UPDATES_KEY` 密钥中；也请在密码管理器里备份一份。

## 许可证

Hando 使用 [MIT 许可证](../../LICENSE)。它实现了 [LocalSend 协议](https://github.com/localsend/protocol)，与 LocalSend 项目没有隶属关系。

除非你明确声明，否则任何有意提交以纳入本项目的贡献都应按 MIT 许可证授权，不附加任何额外条款或条件。
