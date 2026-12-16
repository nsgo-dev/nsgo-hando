---
title: 兼容 LocalSend
description: Hando 如何与官方 LocalSend 应用互传，以及它实现了协议的哪些部分。
group: 参考
order: 30
---

Hando 实现了 [LocalSend 协议](https://github.com/localsend/protocol) 2.2 版。它可以与官方 LocalSend 应用互相收发，对方不需要安装 Hando。

| 部分 | Hando 的实现 |
| --- | --- |
| 发现 | 在 `224.0.0.167` 上组播广播，没有设备应答时扫描本地网络 |
| 传输 | 使用双向 TLS 的 HTTPS；关闭加密时使用普通 HTTP |
| 内容 | 多个文件、文件夹、文字消息和接收 PIN |
| 完整性 | 发送方提供时校验 SHA-256 |

Hando 和 LocalSend 设备只有在使用相同端口和网络时才能互相发现。发送和接收已与 LocalSend CLI 1.18.2 双向测试。

Hando 与 LocalSend 项目没有隶属关系。
