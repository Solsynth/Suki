---
title: MaidCafe
description: Cloud control plane and on-host daemon for MaidKit
---

# MaidCafe

**MaidCafe** is the optional backend for [MaidKit](index.md). It has two parts:

- **MaidCafe Cloud** — a multi-tenant control plane for daemon registration, metrics, notifications, webhooks, terminal relay and quotas.
- **MaidCafe daemon** — a lightweight agent on each host that collects metrics and runs native operations. It only makes outbound connections.

A third binary, `maidkit-priv`, is a root helper for privileged file, systemd, package and firewall operations.

The cloud never opens a connection to a daemon. Daemons publish metrics outbound and poll for webhook and terminal work, so no inbound ports are required.

## Installing the daemon

MaidKit can install MaidCafe for you from the server detail **Cafe** tab:

1. Open the server, switch to **Cafe**, and press **Install daemon**.
2. Choose a download channel and confirm the root install.
3. MaidKit runs the install script over SSH: download the bundle, create the service user, install the binary and config, enable the systemd unit and check health.

The install uses `sudo`; the explainer shown before installation lists every step. **Update MaidCafe** and **Uninstall** live in the same tab, and **View daemon logs** opens the journal.

## Cloud console

The **MaidCafe Cloud** tab in MaidKit (and the hosted web console) manages the fleet:

| Section | Purpose |
|---------|---------|
| Connections | Register daemons, see online/offline state, last seen, metrics and rename or remove |
| Daemons | Per-daemon detail: containers, operations, logs, actions |
| Credentials | Scoped tokens for CI/CD, with allowed daemons/hosts/actions |
| Workspace quota | Maximum daemons, polling interval and metrics retention |
| Notifications | Inbox, unread filter, mark all read |
| Preferences | Per-topic normal / silent / reject, with daemon overrides and a test notification |

Registering a daemon returns a **one-time secret** and a configuration snippet. The secret is not shown again; rotate it from the console if it leaks.

Cloud actions only change metadata and credentials. Because there is no cloud-to-daemon control channel, daemons pick up webhook and terminal requests by polling.

## Daemon configuration

The daemon is configured with TOML (`--config` or `CONFIG_PATH`). Key groups:

| Group | What it controls |
|-------|------------------|
| `[daemon]` | ID, transport (`http`/`stdio`), listen address, metrics secret, intervals, retention, cloud URL and cloud secret |
| `[[daemon.webhooks]]` | Named webhooks with an HMAC secret and the command they run |
| `[[daemon.actions]]` | Named scripts exposed to MaidKit and CI, with working directory, user, environment, timeout and notification flags |
| `[[daemon.jobs]]` | Scheduled jobs (configured in the daemon config; MaidKit does not expose a jobs editor) |
| `[[daemon.alarms]]` | CPU, memory, disk and container-down alarms with thresholds and cooldowns |
| `[[daemon.logAlerts]]` | Log-pattern alerts |
| `[daemon.terminal]` | Enable the terminal endpoint, secrets, users, allowed origins and relay |
| `[daemon.files]` | File API roots, privileged writes and helper profiles |
| `[daemon.priv]` | The `maidkit-priv` integration |

The default listen address is `127.0.0.1:8747`; expose it over a reverse proxy or Tailscale when remote access is needed. The default cloud is `https://mkc.solsynth.dev`; the hosted web console is `https://mkw.solsynth.dev`.

When fronting the daemon with a reverse proxy, gRPC still requires HTTP/2 over cleartext. On Caddy, add `transport http { versions h2c 2 }` to the reverse-proxy route, otherwise the proxy cannot negotiate gRPC. The SSH transport connects to the daemon port directly and uses gRPC when the daemon is up.

## Daemon API

The daemon serves a small HTTP API:

| Area | Endpoints |
|------|-----------|
| Health | `GET /health`, `/api/v1/health`, `/api/v1/metrics` |
| Stream | `GET /api/v1/stream` (SSE) |
| Inventory | `/api/v1/containers`, `/images`, `/processes`, `/systemd`, `/runtimes`, `/database-metrics` |
| Operations | `/api/v1/containers/:id/{start,stop,restart,pause,unpause,kill,remove,pull,update}`, `/processes/:pid/kill`, `/systemd/:unit/:action`, `/compose/:project/:action` |
| Compose | `/api/v1/compose/stacks`, `/scan`, `/:project` |
| Host | `/api/v1/packages/:action`, `/api/v1/firewall/:action` |
| Files | `/api/v1/files/{roots,list,stat,content,read,write,mkdir,move,copy,delete}` |
| Terminal | `GET /api/v1/terminal` (WebSocket), `/api/v1/terminal/sessions` |
| Hooks | `/api/v1/webhooks/:name` (HMAC), `/api/v1/actions/:name` |
| Notifications | `/api/v1/notifications`, `/notifications/test` |

The SSE stream emits `hello`, `metric`, `containers`, `images`, `processes`, `systemd`, `runtimes`, `databaseMetrics` and `logs`, with a ping every 15 seconds.

### WebSocket terminal

```
GET /api/v1/terminal?shell=/bin/bash&user=deploy&cols=120&rows=40
```

- The credential travels as the subprotocol `maidcafe.terminal.<base64url-secret>`; native clients may use `Authorization: Bearer`.
- Frames are `hello`, PTY input/output, `resize`, `exit` and `error`.
- Relayed terminals use the cloud path `/api/daemons/{id}/terminal`; the daemon dials `/api/daemons/{id}/terminal/agent`.

### SSH stdio transport

With `transport = "stdio"`, MaidKit starts `maidcafe-daemon` over SSH and exchanges newline-delimited JSON:

```json
{"type":"request","id":"1","action":"health"}
{"type":"request","id":"2","action":"action","name":"backup","body":{"job":"incremental"}}
```

## Security model

- Metrics and file routes use a metrics/files secret; mutations also carry `X-MaidCafe-Signature` (HMAC-SHA256 over the raw body).
- Webhooks and actions are HMAC-signed; the daemon never runs request bodies as shell syntax, uses fixed absolute commands and avoids `sh -c`.
- The file API is confined to configured roots with `os.Root`; privileged writes go through `maidkit-priv` with a root-owned profile file.
- `maidkit-priv` supports file writes/mkdir/remove, systemd verbs, package install/upgrade/remove and firewall rules, and refuses anything outside its profile.
- Cloud relayed terminal traffic is decrypted at the cloud relay; the audit log records session summaries, not transcripts.
- Container root-store access requires `sudo -n` or the privileged helper; MaidKit shows a sudo guide when it is missing.

## Notifications

Cloud notification topics include:

`daemon.alarm.container_down`, `daemon.alarm.cpu_percent`, `daemon.alarm.disk_used_percent`, `daemon.alarm.memory_used_percent`, `daemon.disconnected`, `daemon.reconnected`, `daemon.notification`, `test.notification`, `user.request`, `webhook.failure` and `webhook.success`.

Daemon-side `daemon.log_alert` and `job.failure` are also delivered when configured. Each topic can be set to **Normal** (push + history), **Silent** (history only) or **Reject** (discard).

## Quotas and retention

Workspace quotas control the maximum number of daemons, the polling interval and metrics retention. The cloud reports the effective quota to workspace members and to daemons for self-tuning. Metrics and logs are retained according to the plan; logs can be uploaded only for containers and composes explicitly marked as managed.

## Related

- [MaidKit](index.md) — the client
- [Valve](../solwatt/valve.md) — workspace membership and quotas
- [Flywheel](../solwatt/flywheel.md) — where MaidKit stores encrypted vault backups
- [Persona](../solwatt/persona.md) — the agent runtime behind Solar Network AI
