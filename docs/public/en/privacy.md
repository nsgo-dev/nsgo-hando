---
title: Privacy and network
description: What Hando sends over the network, what it keeps on your device and the anonymous statistics it can send.
group: Reference
order: 40
---

Hando has no account and no server of its own. Files and messages go directly from one device to the other over your local network.

## Network

| Connection | Why |
| --- | --- |
| Local network, on the port in Settings | Finding nearby devices and transferring files, with a TCP receiver and UDP multicast |
| GitHub | Checking for and downloading updates |
| The author's Umami server | Anonymous [usage statistics](#usage-statistics), unless you turn them off |

- Transfers use HTTPS with mutual TLS by default. Each transfer is tied to the certificate fingerprint of the device you chose, so files and their names never go to another device answering on that address.
- With encryption off, transfers use plain HTTP, which anyone on the same network can read.
- Every device on the local network can see this device's name, type and address while Hando runs. Every transfer waits for you to accept it, unless Quick save accepts it from a favorite. A [receive PIN](settings.md#network) also keeps devices without it from asking.

## On your device

- Settings, favorites and the last 50 finished transfers are stored in the app's data.
- The device's certificate and key are created on first launch and stay in the app's data folder.
- Received files stay in the receive folder you choose. Names that would leave that folder are cleaned, and a file that fails or is cancelled is removed.

## Usage statistics

Unless you turn off **Send usage statistics** under **Privacy** in Settings, Hando sends anonymous statistics to the author's [Umami](https://umami.is/) server. They show which pages of the app are opened and for how long, with the platform, language, window size and a random ID made on install.

They never include device names, addresses, files, messages or anything about your transfers.

When you exchange files with an official LocalSend app, that app handles data under its own policy.

Report problems in [GitHub Issues](https://github.com/nsgo-dev/nsgo-hando/issues), and leave personal data out of a public issue.
