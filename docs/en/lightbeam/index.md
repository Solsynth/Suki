---
title: LightBeam
description: The authoring and distribution services behind Solar Network workspaces
---

**LightBeam** is the Go monorepo for Solar Network's authoring and distribution stack. It hosts the services that SolWatt uses for workspaces, boards, files, mail, AI and app distribution. Like LightHouse, it uses one shared Go platform, a compile-time module registry per service, and one process and database per domain.

## Services

| Service | Product | Owns | Ports |
|---------|---------|------|-------|
| **Valve** | Workspaces | Workspaces, members, roles, per-user permissions, plans, quotas | `5201` / `7201` |
| **Ideask** | Boards | Folders, pages, collections, tasks, assignments, comments, reminders | `5246` / `7246` |
| **Flywheel** | Cloud sync | End-to-end encrypted, package-scoped blob revisions, retention, audit | `5252` / `7252` |
| **Persona** | AI | Agent definitions, conversations, runs, SSE streaming, memories, web search, billing | `8090` / `9095` |
| **Express** | Distribution | Marketplace products, channels, releases, artifacts, developer portal, `express` CLI | `8080` / `9090` |
| **ElecPostal** | Postal | Mailboxes, JMAP/IMAP/POP3/SMTP, spam and sender authentication, custom domains, quota | `8080` / `9090`, plus mail ports |

Valve, Ideask, Flywheel and Persona serve `/health`, `/alive`, `/healthz` and `/api/modules`. Express and ElecPostal keep their upstream surfaces: `/health` and `/api/modules` on Express, `/health` and `/jmap/session` on ElecPostal. ElecPostal also binds SMTP `25`/`587`/`465`, IMAP `143` and POP3 `110` unless configured otherwise.

## Routing

Clients reach the services through Blade using the service name:

```
https://api.solian.app/valve/...
https://api.solian.app/ideask/...
https://api.solian.app/flywheel/...
https://api.solian.app/persona/...
https://api.solian.app/postal/...
```

Express is reached directly at its distribution host (`https://dx.solsynth.dev/api` by default) rather than through the Solar Network gateway.

## Pages

- [Persona](persona.md) — agent runtime and AI API
- [Postal](postal.md) — mail service (ElecPostal)
- [Valve](valve.md) — workspaces, members and plans
- [Ideask](ideask.md) — boards and tasks
- [Flywheel](flywheel.md) — encrypted cloud saves
- [Express](express.md) — app distribution and marketplace

## Clients

- [SolWatt](../solwatt/index.md) — the workspace app
- [GroovyBox](../groovybox/index.md) — the music player, which uses Pulsar rather than LightBeam
- [Termian](../termian/index.md) — the terminal client, which uses Postal for mail
