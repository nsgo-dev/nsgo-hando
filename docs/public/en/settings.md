---
title: Settings
description: Change the device name, network, receive folder, appearance and privacy choices.
group: Use Hando
order: 10
---

Open **Settings** from the sidebar on desktops, the tab bar on phones, or **Settings…** in the **Hando** menu on macOS.

## Identity

**Device name** is the name nearby devices show for this one. **Device type** shows whether Hando presents this device as a desktop or a mobile device.

## Network

The section opens with the address this device receives on, or why its receiver could not start, with **Retry**.

| Setting | What it does |
| --- | --- |
| Port | The port Hando listens and searches on, 53317 by default. Both devices must use the same one. Press **Apply** after changing it. |
| Encryption | HTTPS encrypts transfers. Turn it off only to work with older setups that use plain HTTP. |
| Receive PIN | Senders must enter this PIN before they can send to you. Leave it empty for none. |

## Receiving

| Setting | What it does |
| --- | --- |
| Quick save | Accepts transfers from [favorites](send-and-receive.md#favorites-and-quick-save) without asking. |
| Save received files to | The folder received files go to. **Use default** returns to the default folder. |
| Verify checksums | Rejects a file whose SHA-256 does not match what the sender offered. |

On Android, Hando keeps permission to write to the folder you choose. If it loses that permission, it declines transfers and asks you to choose the folder again.

## Appearance

Choose light, dark or the system's appearance, and English, Simplified Chinese or the system's language.

## Privacy

**Send usage statistics** turns the app's anonymous [usage statistics](privacy.md#usage-statistics) on or off.

## About

Shows the app's version, the LocalSend protocol version and this device's certificate fingerprint, and offers **Check for Updates…**.
