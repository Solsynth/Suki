---
title: Messager API
description: Chat rooms, messages, reactions, voice clips and realtime calls
outline: false
---

# Messager API

**Messager** handles chat: rooms, direct messages, groups, messages, reactions, pins, invites, voice clips and LiveKit-backed calls. It was split out of Sphere and is now a standalone LightHouse service.

Gateway prefix: `https://api.solian.app/messager`

Websocket endpoint name: `messager` (used as the `endpoint` field in packets sent to the gateway, see [Routing](../developers/routing.md)).

## Rooms

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/chat` | Chat summary and unread counts |
| `POST` | `/chat` | Create a room |
| `PATCH`/`DELETE` | `/chat/:id` | Update or delete a room |
| `GET` | `/chat/public/:scope/:chatSlug` | Public room by scope and slug |
| `POST` | `/chat/direct` | Create or open a direct message |
| `GET` | `/chat/direct/:accountId` | Direct room with an account |
| `GET`/`POST` | `/chat/:id/members` | Members, kicks and timeouts |
| `GET`/`POST` | `/chat/:id/invites` | Invites |
| `GET`/`POST` | `/chat/:id/groups` | Room groups/folders |

## Messages

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/chat/:id/messages` | Message history (cursor pagination) |
| `POST` | `/chat/:id/messages` | Send a message |
| `PATCH`/`DELETE` | `/chat/:id/messages/:messageId` | Edit or delete a message |
| `GET` | `/chat/:id/messages/:messageId` | Single message |
| `POST` | `/chat/:id/messages/placeholder` | Send an encrypted-message placeholder |
| `POST` | `/chat/:id/sync` | Incremental room sync |
| `POST` | `/chat/sync` | Global sync across rooms |
| `POST` | `/chat/:id/messages/voice` | Send a voice clip |
| `GET` | `/chat/:id/voice/:voiceId` | Fetch a voice clip |
| `GET` | `/chat/messages/search` | Search messages (room filter in query) |
| `GET` | `/chat/:id/messages/:messageId/reactions` | List reactions |
| `POST` | `/chat/:id/messages/:messageId/reactions` | Add a reaction (`symbol` in the body) |
| `DELETE` | `/chat/:id/messages/:messageId/reactions/:symbol` | Remove a reaction |
| `GET` | `/chat/:id/pins` | Pinned messages |
| `POST` | `/chat/:id/pins` | Pin a message |
| `DELETE` | `/chat/:id/pins/:pinId` | Unpin a message |

## Threads and redirects

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/chat/:id/messages/:messageId/thread` | Message thread |
| `POST` | `/chat/:id/messages/redirect` | Redirect/repost messages (`message_ids` in the body) |

Bots can send localized placeholders for encrypted messages, and clients receive a placeholder expiry event rather than ciphertext when they do not have the MLS state.

## Calls (LiveKit)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/chat/realtime/:roomId` | Read the ongoing call |
| `GET` | `/chat/realtime/:roomId/join` | Join token for a call |
| `POST` | `/chat/realtime/:roomId` | Start a call |
| `DELETE` | `/chat/realtime/:roomId` | End a call |
| `GET` | `/chat/realtime/:roomId/participants` | Participants |
| `POST` | `/chat/realtime/:roomId/kick/:accountId` | Kick a participant |
| `POST` | `/chat/realtime/:roomId/mute/:accountId` / `unmute/:accountId` | Mute or unmute |
| `POST` | `/chat/realtime/:roomId/invite/:accountId` | Invite a participant |

See [Realtime Call](../developers/realtime-call.md) for the client flow.

## E2EE / MLS

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/chat/:id/e2ee/enable` | Enable end-to-end encryption for a room |
| `POST` | `/chat/:id/mls/enable` | Enable MLS for a room |

The MLS group state itself is managed through Stargate's `/e2ee/mls/...` endpoints; Messager fans out the group payloads.

## Permissions

Chat endpoints use keys such as `chat.rooms`, `chat.messages`, `chat.search`, `chat.reactions`, `chat.pins`, `chat.members`, `chat.invites`, `chat.groups`, `chat.e2ee`, `chat.realtime`, `chat.voice` and `chat.realms`. The live permission manifest is at `/.well-known/permissions`.
