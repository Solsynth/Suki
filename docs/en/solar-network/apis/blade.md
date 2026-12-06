---
title: Blade Gateway API
description: Service routing, websocket gateway, health and relay discovery
outline: false
---

# Blade Gateway API

**Blade** is the edge gateway. It proxies HTTP, terminates websockets, watches service health and publishes the L4 relay catalog. It is not a feature service and has no account API of its own.

Base URL: `https://api.solian.app`

## Gateway endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/.well-known/routes` | Machine-readable route map |
| `GET` | `/health` | Gateway health |
| `GET` | `/health/:service` | Per-service health |
| `GET` | `/relays` | Public relay catalog (clients pick the nearest relay) |
| `GET` | `/config/site` | Public site configuration |
| `GET` | `/meta` | Gateway metadata |
| `GET` | `/ws` | Websocket gateway (see below) |

Service endpoints are proxied as `/<service>/<path>`; see [Routing and Gateway](../developers/routing.md) for the full rules.

## Websocket

```
wss://api.solian.app/ws?namespace=dev.solsynth.solian&tk=<access-token>
```

- `namespace` isolates connection registries and presence per product. Solian uses `dev.solsynth.solian`.
- Authentication accepts the usual `Authorization` header, the `AuthToken` cookie, or `?tk=` for browsers and native websocket clients.
- The gateway sends keep-alive pings; a connection without heartbeats expires.
- Ack-capable clients can send `session.resume` on connect and `session.ack` for frames carrying `_ack_id` to get at-least-once delivery of `messages.*` packets.

Full packet format, event types and the ack protocol are documented in [Routing and Gateway](../developers/routing.md) and [Chat](../developers/chat.md).

## Service discovery

Blade combines a static service table with live registrations from `DyServiceDiscoveryService` over gRPC. Registered instances take precedence over configured addresses, and health checks are shared across gateway replicas through Redis. See `internal/blade/docs/SERVICE_REGISTRY.md` in the LightHouse repository for the operational details.

## L4 relays

Relay nodes are deployed outside the cluster and register through the gateway control plane. `GET /relays` is public and returns each relay's host, port, region, weight and health; clients sort by latency and connect to the best one. TLS is passed through end-to-end — relays never terminate it.
