---
title: LocalSend compatibility
description: How Hando works with the official LocalSend apps and what it implements of the protocol.
group: Reference
order: 30
---

Hando implements version 2.2 of the [LocalSend protocol](https://github.com/localsend/protocol). It sends to and receives from the official LocalSend apps, so the other device does not need Hando.

| Part | In Hando |
| --- | --- |
| Discovery | Multicast announcements on `224.0.0.167`, with a scan of the local network when no one answers |
| Transport | HTTPS with mutual TLS, or plain HTTP when encryption is off |
| Transfers | Several files, folders, text messages and receive PINs |
| Integrity | SHA-256 checksums, when the sender offers them |

Hando and LocalSend devices find each other only when they use the same port and network. Sending and receiving have been tested both ways against the LocalSend CLI 1.18.2.

Hando is not affiliated with the LocalSend project.
