---
title: Presence Activity
description: "Solar Network tracks two kinds of presence: the account status and presence activities."
---

# Presence Activity

Solar Network tracks two kinds of presence: the **account status** (a short label such as "Working" or "On a break") and **presence activities** (what the account is doing, such as a track playing or a game session).

## Account status

**Service:** Stargate — `/stargate/accounts/...`

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/accounts/me/statuses` | Current status, including your devices |
| `PATCH` | `/accounts/me/statuses` | Update the status |
| `POST` | `/accounts/me/statuses` | Create a status |
| `DELETE` | `/accounts/me/statuses` | Clear the status |
| `GET` | `/accounts/:name/statuses` | Public status of another account |

Request body:

```json
{
  "attitude": "positive",
  "type": "default",
  "is_automated": false,
  "label": "Working on docs",
  "symbol": "✍️",
  "app_identifier": "dev.solsynth.solian",
  "icon_id": null,
  "background_id": null,
  "meta": {},
  "cleared_at": null
}
```

| Field | Notes |
|-------|-------|
| `attitude` | `positive`, `negative` or `neutral` |
| `type` | Status category understood by the client |
| `is_automated` | `true` when a client or integration set it, not the user |
| `label` / `symbol` | Short text and emoji shown next to the avatar |
| `app_identifier` | App that owns the status |
| `icon_id` / `background_id` | Optional artwork references |
| `cleared_at` | Optional expiry time |

Updating requires `accounts.statuses.update`, creating requires `accounts.statuses.create`.

## Activities (now playing)

Activities moved to **Pulsar** in LightHouse. The `account.presence.activities.updated` websocket event still announces changes, but the data comes from the media sessions:

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/pulsar/sessions/now-playing` | Read or publish your now-playing session |
| `POST` | `/pulsar/sessions/pause` / `/sessions/end` | Pause or end playback |
| `GET` | `/pulsar/users/:identifier/now-playing` | Public now-playing for an account |
| `GET` | `/pulsar/presence/friends/activities` | Activities of accounts you follow |

## Presence artwork

Accounts can upload a small image that decorates their current activity:

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/stargate/presence/artworks` | Upload an artwork (deduplicated by hash) |
| `GET` | `/stargate/presence/artworks/:hash` | Fetch the artwork bytes |

Requires the `presences.artwork.manage` permission for uploads.

## Realtime events

| Event | Meaning |
|-------|---------|
| `account.status.updated` | The account status changed |
| `account.presence.activities.updated` | The account's activities changed (e.g. a new track) |

Both are delivered through the Blade websocket gateway. Clients should re-fetch the status or activity payload after receiving an event, since the event only signals the change.

## Presence providers

Deployments can scan external presence sources and mirror them as statuses:

- **Steam** — `POST /stargate/admin/accounts/presences/steam/scan` (plus `/scan/:name` and `/scan-by-steam-id/:steamId`)

Scanning requires the `presences.scan` permission and is intended for the server's scheduled jobs, not clients.
