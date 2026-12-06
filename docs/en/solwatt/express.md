---
title: Express
description: App distribution, marketplace and developer portal
outline: false
---

# Express

**Express** (DistributionCenter) is the release control plane and marketplace for Solsynth apps. It stores publisher-owned products, channels, releases and artifacts, powers update checks, and hosts reviews and the developer portal. Releases also sync to GitHub, GitLab, Gitea and webhooks.

Base URL: `https://dx.solsynth.dev/api` by default. Clients can also reach it through the gateway as `https://api.solian.app/express/...`.

## Products and releases

- A product belongs to one Sphere publisher and has a publisher-scoped slug, localized names/descriptions, icon, background and previews.
- Built-in channels: `stable`, `beta`, `nightly`, `rolling`; products can add custom channels.
- Releases are `draft`, `published` or `yanked`; a release can belong to several channels.
- Artifacts store an S3 object key or an external download URL, plus platform, architecture, MIME type, size and hash.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/products/:productID` | Product detail |
| `GET` | `/products/:productID/releases` | Public releases |
| `GET` | `/products/:productID/channels` | Channels |
| `POST` | `/publishers/:publisherName/products` | Create a product |
| `POST` | `/products/:productID/artifacts/upload-url` | Presigned artifact upload |
| `POST` | `/products/:productID/releases` | Create a release |
| `POST` | `/products/:productID/releases/:releaseID/artifacts` | Attach an artifact |
| `POST` | `/products/:productID/releases/:releaseID/publish` | Publish |
| `POST` | `/products/:productID/releases/:releaseID/yank` | Yank |
| `GET` | `/artifacts/:artifactID/download` | Count and redirect to the artifact |

## Update checks

```
GET /products/:productID/update?current_version=...&os=...&architecture=...&channel=...
```

Channels, platform and architecture must match exactly; there is no implicit fallback. The response returns the newest published release strictly greater than `current_version`, or the newest matching release when the current version is unknown. Checks are recorded as telemetry.

## Retention

By default the newest three published releases per channel keep their artifacts. Channels can lower this or disable cleanup. Draft artifacts and artifacts of yanked releases are deleted after 14 days. Metadata remains and the artifact reports `expired: true`; external download URLs are never removed.

## Reviews

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/products/:productID/reviews` | Reviews |
| `GET`/`PUT`/`DELETE` | `/products/:productID/reviews/mine` | Your review |
| `POST` | `/products/:productID/reviews` | Create a review |
| `PUT`/`DELETE` | `/products/:productID/reviews/:reviewID/reply` | Publisher reply |

Reviews are one per account per product, rated 1–5, with a comment and an author snapshot.

## Release sync

Publishers can connect repositories and mirror release metadata:

```
GET/POST/PUT/DELETE /publishers/:publisherName/sync/connections
GET  /publishers/:publisherName/sync/github/status
GET  /api/sync/github/callback
GET/POST/PUT/DELETE /products/:productID/sync/links
POST /products/:productID/sync/links/:linkID/redeliver
GET  /products/:productID/sync/tags|commits
POST /products/:productID/sync/changelog
```

Destinations: GitHub, GitLab, Gitea and webhooks. Sync secrets are sealed with a 32-byte key; delivery uses a durable outbox with exponential backoff.

## Developer portal

Express hosts the developer portal: developers, custom apps and secrets, bots and API keys, mini apps, and app products.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/developers`, `/developers/:name` | Developers |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/apps[/:appId]` | Custom apps |
| `GET`/`POST`/`DELETE` | `/private/apps/:appId/secrets[/:id]` | App secrets |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/bots[/:botId]` | Bots |
| `GET`/`POST`/`DELETE` | `/private/bots/:botId/keys[/:keyId]` | Bot keys |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/miniapps[/:id]` | Mini apps |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/apps/:appId/products[/:productId]` | App products |
| `GET` | `/custom-apps`, `/miniapps`, `/bots/:botId` | Public developer surfaces |

## CLI

The `express` CLI covers authentication, products, channels, releases, artifacts, update checks, upload keys and sync:

```bash
express auth login
express product create
express release create --product <id> --version 1.2.3
express artifact upload --product <id> --release <id> --file app.msix
express release publish --product <id> --release <id>
express update check --product <id> --current 1.2.2 --os windows --arch x86_64
```

Configure the base URL with `--base-url`, `DISTRIBUTION_API_URL` or `DISTRIBUTION_BASE_URL`. Credentials are stored under the platform config directory.

## Ports and auth

- HTTP `:8080`, gRPC `:9090` (move one when co-hosting with Postal).
- Bearer tokens are validated by Stargate; publisher routes additionally require Sphere publisher membership and a fine-grained permission such as `distribution.releases.publish`.
- Express serves `DyCustomAppService` and a `distribution` capability over gRPC.
