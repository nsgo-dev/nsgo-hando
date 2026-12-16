---
title: Troubleshooting
description: What to check when devices do not find each other or a transfer does not start.
group: Use Hando
order: 20
---

Start with **Refresh** on the **Nearby** page. It announces this device again, checks your favorites and scans the local network.

## Devices do not find each other

- Connect both devices to the same network. Hando does not send over the internet.
- On macOS and iOS, allow Hando under **Privacy & Security** › **Local Network** in the system settings.
- Use the same [port](settings.md#network) on both devices.
- Guest networks and some routers keep devices from reaching each other. Try another network, or a phone's hotspot.
- Allow Hando through a firewall when your system asks, so other devices can reach it.

## A transfer does not start

| Message | What to do |
| --- | --- |
| The receiver asked for a PIN | Enter the PIN set on the receiving device. |
| The receiver is busy with another transfer | Wait for its current transfer to finish, then send again. |
| The receiver declined the transfer | Ask the other person to accept it. |

## The receiver could not start

Another app may already use the port. Quit it and press **Retry** under [Network](settings.md#network), or choose another port on both devices.

## Received files are missing

Check the folder under **Save received files to** in [Settings](settings.md#receiving). On Android, if Hando asks you to choose the folder again, choose it in Settings and send again.
