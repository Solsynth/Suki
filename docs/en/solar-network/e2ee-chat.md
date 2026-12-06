---
title: Encrypted Chats
description: End-to-end encrypted messaging with MLS
---

# Encrypted Chats

Solian supports **end-to-end encrypted** chats using MLS (Messaging Layer Security). When a room is encrypted, message content is encrypted on the sender's device and can only be decrypted by members' devices — the server only stores ciphertext.

## Enabling encryption

Encryption is opt-in per chat room:

1. Open the chat room and its details menu.
2. Choose **Enable MLS** (available to room owners).
3. Solian creates the MLS group and distributes it to members' devices.

Once enabled, the room shows an encrypted state and every new message is sent as ciphertext. Existing history is not retroactively encrypted.

## What encryption covers

| Content | Encrypted |
|---------|-----------|
| Text messages | Yes |
| Attachments | Yes (the file itself still lives in the drive) |
| Reactions | No — reactions are metadata, not message content |
| Voice clips | Not in the current version |
| Message redirects | Not available from encrypted rooms |
| Push notifications | Only a localized placeholder is sent |

## Multiple devices

Each signed-in device has its own MLS key package. When you add a member or a new device, the client sends Welcome messages so the new device can join the group.

- Keep devices signed in and up to date; a device that falls too far behind may need to rejoin.
- Key packages are managed automatically by the app when you sign in or add a device.
- Revoking a device (in the security settings) removes it from future group updates.

## Placeholders

Clients that do not have the group state — a fresh device, a web session, or a push notification — show a localized placeholder instead of the ciphertext. The placeholder expires when the message is no longer retrievable. This is expected behaviour, not data loss: sign in on a device that is a group member to read the message.

## Resetting a group

If the group state is corrupted or a member is stuck, a room owner can choose **Reset MLS** from the room menu. This rotates the group and re-bootstraps it for current members. Messages sent under the old group remain unreadable on devices that did not store the old keys.

## Good to know

- Encryption protects message content, not metadata such as who sent a message, when, or to which room.
- Server-side moderation and search operate on E2EE room metadata only, not on message content.
- Losing all devices with the group state can make old messages unrecoverable. There is no server-side key escrow.
