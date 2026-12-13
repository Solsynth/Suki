---
title: API Reference
description: Service-by-service HTTP API reference for the Solar Network and LightBeam backends
outline: false
---

# API Reference

The content below is intended for developers and requires some technical background to understand.

::: warning
Before starting development with Solar Network, please ensure you have fully understood and agreed to the [Solar Network Developer Agreement](https://solsynth.dev/en/legal/solar-network-dev)
:::

## How this section is organized

Solar Network's backend is split across two Go fleets. **LightHouse** serves the social platform. **LightBeam** serves SolWatt, Solsynth Express and the Postal mail product. Both fleets share one gateway, so every endpoint lives under a service prefix:

```
https://api.solian.app/<service>/<path>
```

The service then receives the request as `/api/<path>`. See [Routing and Gateway](../developers/routing.md) for the exact rules, authentication and websocket details.

## Services

| Service | What it handles | API reference |
|---------|-----------------|---------------|
| **Stargate** | Accounts, authentication, OIDC, wallet, realms, check-in and calendar, progression, relationships, tickets, NFC, E2EE/MLS | [Stargate API](stargate.md) |
| **Sphere** | Posts, publishers, timelines, tags, collections, surveys, stickers, livestreams, ActivityPub | [Sphere API](sphere.md) |
| **Messager** | Chat rooms, messages, reactions, pins, invites, voice clips, realtime calls | [Messager API](messager.md) |
| **Pulsar** | Playback tracking, now-playing, scrobbles, lyrics, media catalog, collections, Bangumi sync | [Pulsar API](pulsar.md) |
| **Metoer** | Notifications, push delivery (FCM/APNs/SOP), notification preferences | [Metoer API](metoer.md) |
| **DysonFS** | File uploads, storage pools, quota, WebDAV, WOPI, S3 gateway | [DysonFS API](filesystem.md) |
| **Blade** | Gateway, service discovery, websocket gateway, L4 relays | [Blade API](blade.md) |

## LightBeam services

**LightBeam** runs the services behind SolWatt's workspaces, boards, encrypted saves and mail, along with Solsynth Express for app distribution and Persona for AI agents. Each service is a separate process with its own database, and Blade routes requests by the first path segment.

| Service | What it handles | Gateway prefix |
|---------|-----------------|----------------|
| **Valve** | Workspaces, members, roles, plans and quotas | `/valve` |
| **Ideask** | Folders, pages, collections, tasks and comments | `/ideask` |
| **Flywheel** | End-to-end encrypted blob revisions and audit | `/flywheel` |
| **Persona** | Agent definitions, conversations, runs and AI billing | `/persona` |
| **Solsynth Express** | Marketplace products, releases, artifacts and developer portal | `/express` |
| **ElecPostal** | Mailboxes, messages, JMAP and mail settings | `/postal` |

Most services use their own name as the gateway prefix. ElecPostal is the exception and is reached through `/postal`. Solsynth Express also answers directly at `https://dx.solsynth.dev/api`. Authentication is the same as on LightHouse: send a Stargate bearer token, and public routes work without one.

The [SolWatt pages](../../solwatt/index.md) describe what each service is for, how permissions are resolved and which parts of a workflow belong together. The [playground](playground.md) is the companion for exact requests. Pick a service from the dropdown, open an operation, and the form shows its path parameters, body schema and response shape.

## Machine-readable manifests

Some contracts are published as manifests instead of prose, and can be fetched directly:

| Manifest | URL |
|----------|-----|
| Permission keys | `https://api.solian.app/.well-known/permissions` |
| Error codes | `https://api.solian.app/.well-known/error-codes` |
| OpenID configuration | `https://api.solian.app/.well-known/openid-configuration` |
| OpenID JWKS | `https://api.solian.app/.well-known/jwks` |
| WebAuthn related origins | `https://api.solian.app/.well-known/webauthn` |
| Service relays | `https://api.solian.app/relays` |

## Interactive playground

The full spec is generated from the LightHouse and LightBeam route registrations and embedded in the [API Playground](playground.md). It includes request and response schemas resolved from the Go types, the shared error schema and the error-code registry.

- [API Playground](playground.md) — try requests from the browser
- [OpenAPI JSON](/openapi.json) — download the machine-readable document
- [Error codes](error-codes.md) — every registered code by category

Runtime Swagger at `/swagger/<service>/…` is still retired. The playground is a static OpenAPI document served by this site and produced by `scripts/openapi-gen` in the Suki repository; rerun it when routes or models change.
