---
title: End-to-End Encryption (MLS)
description: How encrypted chat works on Solar Network
---

# End-to-End Encryption (MLS)

Solar Network encrypts chat with **MLS** (Messaging Layer Security), using OpenMLS on the client. The server never sees plaintext: it stores encrypted payloads and routes MLS envelopes between devices.

## Pieces

| Piece | Where | Role |
|-------|-------|------|
| Key packages | Stargate `/e2ee/mls/devices/me/kps` | One per device; lets other members add you to a group |
| Group state | Stargate `/e2ee/mls/groups/:groupId/...` | Commit, epoch and group info bookkeeping |
| Envelopes | Stargate `/e2ee/mls/envelopes/...` | Per-device delivery of MLS handshake/Welcome messages |
| Room encryption mode | Messager `/chat/:id/mls/enable` | Marks a room as MLS-encrypted |
| Encrypted messages | Messager `/chat/:id/messages` | Ciphertext plus `encryption_meta` |

## Enabling a room

```
POST /messager/chat/{roomId}/mls/enable
```

The response carries the MLS group ID to use. The caller must be a room owner with MLS-capable devices.

## Device lifecycle

1. On start, publish a key package:

```
PUT /stargate/e2ee/mls/devices/me/kps
```

2. Before adding a member, check that the account has a usable device:

```
GET /stargate/e2ee/mls/users/{accountId}/ready
```

3. Bootstrap the group with the initial member set, then fan out Welcome messages to their devices:

```
POST /stargate/e2ee/mls/groups/{groupId}/bootstrap
POST /stargate/e2ee/mls/groups/{groupId}/welcome/fanout
```

4. On membership changes, commit and fan out again:

```
POST /stargate/e2ee/mls/groups/{groupId}/commit
POST /stargate/e2ee/mls/groups/{groupId}/commit/fanout
```

## Sending and receiving

Send a message with ciphertext and metadata:

```json
{
  "content": "<ciphertext>",
  "encryption_meta": {
    "scheme": "chat.mls.v2",
    "epoch": 7
  }
}
```

Rules enforced by Messager:

- E2EE rooms reject plaintext (`chat.e2ee_payload_required`).
- MLS rooms require scheme `chat.mls.v2` and a matching epoch (`chat.mls_payload_required`, `CHAT_E2EE_MLS_EPOCH_MISMATCH`).
- If the group is not bootstrapped yet, the send fails with `chat.e2ee_mls_group_not_ready`.

Devices that are behind pull pending envelopes:

```
GET  /stargate/e2ee/mls/envelopes/pending
POST /stargate/e2ee/mls/envelopes/{envelopeId}/ack
```

## Realtime events

| Event | Meaning |
|-------|---------|
| `system.mls.epoch_changed` | The room's group epoch advanced; refresh group state |
| `chat.mls_payload_required` | A send was rejected because it lacked a valid MLS payload |
| `messages.placeholder.expired` | A placeholder for an undecryptable message expired |
| `e2ee.kp.depleted` | This device is running out of key packages; upload more |
| `e2ee.group.reset` | The group was reset and must be re-bootstrapped |

## Recovery and limits

- **Device revoke** (`POST /stargate/e2ee/mls/devices/:deviceId/revoke`) requires an interactive session and sudo elevation.
- **Group reset** (`POST /stargate/e2ee/mls/groups/:groupId/reset`) rotates the group; members must rejoin.
- MLS rooms show localized placeholder text to clients that do not have the group state, including push notifications, instead of raw ciphertext.
- Voice clips are not encrypted in the current MLS version (`CHAT_E2EE_VOICE_NOT_SUPPORTED_V1`), and message redirects are not available from E2EE sources.
