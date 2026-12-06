---
title: Network and Connection Settings
description: Relays, IP overrides and connection diagnostics in Solian
---

# Network and Connection Settings

Solian ships several network tools under **Settings → Connection**. They are client-side features: they change how the app reaches Solar Network, not what the server does.

## Relay Route

Solar Network publishes a catalog of L4 relays through the gateway. Relay Route lets Solian send traffic through a relay close to you:

- **Auto (fastest)** measures the relays and the direct connection, then uses the fastest.
- **Direct** connects straight to the server.
- **A specific relay** can be pinned manually.

Relays pass TLS through end-to-end, so the certificate still belongs to the server and encryption is unchanged. A relay that fails to connect is disabled automatically and the app falls back to direct; you can re-enable it with **Use it again**.

If the server announces no relays, the option is hidden.

## Connection Status

**Connection Status** shows the current API server, websocket state and the status page at `status.solsynth.dev`. Use it first when requests fail or chat stops updating.

## Connectivity Self-Check

Runs the same health check twice — once normally and once through your IP override — and reports success rate, average latency and HTTP status for each path. This is the quickest way to tell whether an override is helping or breaking connectivity.

## IP Override

IP Override changes DNS resolution for selected domains, for example to force a specific Cloudflare edge.

- **Off** — normal DNS.
- **Mixed** — only the listed domains use the override, everything else stays normal.
- **Complete** — every request uses the override.

Enter one `IP` or `IP:PORT` per line, and list exact hosts or suffixes such as `.solian.app`. The self-check compares the two paths side by side.

## Media Proxy

The media proxy runs a small local HTTP server on your device to cache and stream media. It improves playback on slow connections but uses local disk and a local port; disable it if you prefer direct media requests.

## Data saving and weak connections

| Setting | Effect |
|---------|--------|
| Data Saving Mode | Loads images and media in lower quality or on demand |
| Weak Connection Mode | Reduces concurrent requests and retries more patiently |
| Image Compression | Compresses images before upload |
| Snow effects / festival features | Decorative effects that can be turned off to save resources |

## Cloudflare IP Speed Test

**Cloudflare IP Speed Test** scans Cloudflare IP ranges, measures latency and download speed, and suggests the fastest edge for your location. Combine it with IP Override if you are far from the default edge.

## WebDAV and backups

**Settings → WebDAV** issues personal WebDAV tokens so you can mount your Solar Network drive in Finder, Explorer or a file manager. Each token is shown only once and can be revoked at any time. Standard WebDAV clients use the token ID as the username and the secret as the password.

## Update channel

The update channel (stable or rolling) is configured in the About/Update section. Rolling builds receive fixes sooner but may contain regressions; stable builds lag behind. Keep the app updated — Solar Network does not version its API per client.
