---
title: Routing and Gateway
description: Learn how Solar Network API routing works
---

Solar Network's backend is a microservice fleet behind a single gateway called **Blade**, so every request has to name both the service and the path.

The basic structure is:

```
<BaseURL>/<ServiceID>/<Path>
```

Blade forwards that to the service as `/api/<Path>`.

```bash
export BASE_URL="https://api.solian.app"
export SERVICE_ID="stargate"
export PATH="/accounts/me"
echo $BASE_URL/$SERVICE_ID$PATH
# https://api.solian.app/stargate/accounts/me
```

## Service Responsibilities

| Service ID | Service | Responsibilities |
|------------|---------|------------------|
| `stargate` | Stargate | Authentication, accounts, OIDC, wallet, realms, check-in, progression, relationships, tickets, NFC, E2EE/MLS |
| `sphere` | Sphere | Posts, publishers, timelines, tags, collections, surveys, stickers, livestreams, ActivityPub |
| `messager` | Messager | Chat rooms, messages, reactions, pins, voice clips, realtime calls |
| `pulsar` | Pulsar | Playback tracking, now-playing, scrobbles, lyrics, media catalog, collections, Bangumi sync |
| `ring` | Metoer | Notifications and push delivery (service name `metoer`, routed as `ring`) |
| `drive` | DysonFS | File uploads, storage, quota, WebDAV, WOPI, S3 |
| `blade` | Blade | Gateway, websocket, discovery (no account API) |

!!! note "Old service names"

    The service IDs above are the LightHouse names. Legacy DysonNetwork names such as `passport`, `padlock` and `develop` are **not** routable. Some deployments keep a `ring` alias for Metoer so older clients keep working — prefer `stargate` for anything identity-related.

## Special routes

A few prefixes bypass the `/<service>/<path>` rule and are mounted directly on the gateway:

| Prefix | Target | Notes |
|--------|--------|-------|
| `/.well-known/openid-configuration`, `/jwks`, `/webauthn`, `/permissions`, `/error-codes` | Stargate | Public manifests |
| `/.well-known/webfinger` | Sphere | ActivityPub discovery |
| `/activitypub`, `/api/activitypub` | Sphere | Federation |
| `/pulsar/*` | Pulsar | Maps to Pulsar's `/api/*` directly |
| `/share/*`, `/m/*` | Pulsar | Public share pages |
| `/swagger/<service>/…` | any | Only works if that service still mounts a swagger handler (DysonFS may; most do not) |
| `/ws` | Blade | Websocket gateway |

## Authentication

Requests authenticate in one of three ways, in this order:

1. `Authorization: Bearer <access-token>`
2. the `AuthToken` cookie
3. the `?tk=<access-token>` query parameter (for browsers and websocket clients that cannot set headers)

Only Stargate validates tokens locally. Every other service calls Stargate's `DyAuthService.Authenticate` over mTLS gRPC and caches the result for about an hour, so a revoked token may take up to that long to stop working across the fleet.

## Errors

The gateway itself returns JSON errors before a request reaches a service:

```json
{ "code": "ROUTE_NOT_FOUND", "error": "route not found" }
```

| Code | Meaning |
|------|---------|
| `ROUTE_NOT_FOUND` | No service matches the first path segment |
| `SERVICE_UNAVAILABLE` | The service is registered but has no healthy instance |
| `MAINTENANCE_MODE` | The fleet or the target service is in maintenance |

Services use their own error format (`{"code": "...", "error": "..."}`) with codes listed at `GET /.well-known/error-codes`.

## Websocket

The websocket gateway is served by Blade at:

```
wss://api.solian.app/ws?namespace=dev.solsynth.solian&tk=<access-token>
```

- **Namespace** scopes connections, online presence and pushes. Two connections with the same account and device in different namespaces are independent. Solian uses `dev.solsynth.solian`; other first-party clients use their own product ID.
- **Auth** uses the same three mechanisms as HTTP.
- The gateway sends keep-alive pings; a connection that stops answering expires.
- Maximum inbound packet size is 4 KB by default (per-namespace overrides are possible).

### Packet format

```json
{
  "type": "messages.new",
  "data": { },
  "endpoint": "messager",
  "errorMessage": "optional error text",
  "_ack_id": "optional ack id"
}
```

| Field | Direction | Description |
|-------|-----------|-------------|
| `type` | both | Packet type, e.g. `messages.new`, `notifications.new`, `ping` |
| `data` | both | Payload; shape depends on `type` |
| `endpoint` | client → server | Target service ID (`messager`, `sphere`, …) so the gateway can forward the packet |
| `errorMessage` | server → client | Error text, if the packet failed |
| `_ack_id` | server → client | Present on ack-tracked `messages.*` frames |

Server-sent packets do not carry `endpoint`.

### Events you can receive

| Family | Examples |
|--------|----------|
| Chat | `messages.new`, `messages.update`, `messages.delete`, `messages.delivered`, `messages.pinned`, `messages.reaction.removed`, `messages.placeholder.expired`, `system.member.joined`, `system.member.left`, `system.call.member.joined`, `system.mls.epoch_changed`, `chat.mls_payload_required` |
| Notifications | `notifications.new` |
| Presence | `account.status.updated`, `account.presence.activities.updated` |
| Wallet | `wallet.transaction.created`, `wallet.transaction.confirmed`, `wallet.transaction.refunded`, `wallet.transaction.expired`, `wallet.pocket.updated`, `wallet.fund.contributed`, `wallet.fund.completed` |
| E2EE | `e2ee.kp.depleted`, `e2ee.group.reset` |
| Session | `ping` / `pong` |

### At-least-once delivery

When the deployment enables ack tracking, clients can opt in per connection:

1. On connect, send `{"type":"session.resume","data":null}` to replay pending `messages.*` frames.
2. For every frame that carries `_ack_id`, reply with:

```json
{"type":"session.ack","data":{"ack_id":"5f0d1c2e-..."}}
```

Acks are idempotent; re-sending an old ack is a no-op. `session.resume` replays at most 64 frames and does not clear them — only an ack does. Clients must therefore treat `messages.*` frames as idempotent by message ID.

Connections that never send `session.resume` or `session.ack` keep the legacy fire-and-forget behaviour.

## Service discovery and relays

Blade merges a static service table with live gRPC registrations (`DyServiceDiscoveryService`). Registered instances take precedence, and health is shared across gateway replicas through Redis. Relays register separately through the gateway control plane and appear in the public `GET /relays` catalog; clients sort them by latency and connect directly (TLS is passed through, never terminated).

## Rate limits

The default gateway limit is 120 requests per minute with a small burst allowance. Production deployments may adjust it.
