---
title: Sphere API
description: Posts, publishers, timelines, surveys, stickers, livestreams and ActivityPub
outline: false
---

# Sphere API

**Sphere** is the community service: posts, publishers, timelines, tags, collections, surveys, stickers, livestreams and ActivityPub federation.

Gateway prefix: `https://api.solian.app/sphere`

These paths reach the service as `/api/...`; ActivityPub and `.well-known/webfinger` are also mounted at the gateway root, see [Routing](../developers/routing.md).

## Posts

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/posts` | Timeline listing (supports `mode=personalized\|hot\|latest`, filters and cursor) |
| `GET` | `/posts/featured` | Featured posts |
| `GET` | `/posts/drafts`, `/posts/bookmarks` | Current account's drafts and bookmarks |
| `GET` | `/posts/:id` or `/posts/:id/:slug` | Post detail |
| `GET` | `/posts/:id/replies` | Replies (featured, pinned and threaded variants) |
| `GET` | `/posts/:id/thread`, `/chain` | Thread and post chain |
| `POST` | `/posts` | Create a post |
| `PATCH`/`DELETE` | `/posts/:id` | Update or delete a post |
| `POST` | `/posts/:id/reactions` | Add or change a reaction |
| `POST` | `/posts/:id/bookmark`, `/pin` | Bookmark or pin |
| `POST` | `/posts/:id/awards` | Award (tip) a post from a wallet |
| `GET`/`POST` | `/posts/:id/sponsor` | Sponsored post bidding |
| `GET` | `/posts/:id/analytics` | Post analytics |

## Taxonomies and collections

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/posts/tags`, `/posts/categories` | Tag and category taxonomies |
| `POST` | `/posts/tags/:slug/claim` / `release` | Claim or release tag ownership |
| `GET`/`POST` | `/publishers/:name/collections` | Publisher collections |
| `POST` | `/publishers/:name/collections/:id/subscribe` | Follow a collection |

## Publishers

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/publishers` | Search and create publishers |
| `GET`/`PATCH`/`DELETE` | `/publishers/:name` | Publisher detail and settings |
| `GET`/`POST` | `/publishers/:name/members` | Members and roles |
| `GET`/`POST` | `/publishers/:name/subscribe` | Subscriptions and requests |
| `GET` | `/publishers/:name/rating` | Publisher rating |
| `GET` | `/publishers/:name/stats`, `/heatmap` | Publisher statistics |
| `GET`/`POST` | `/publishers/:name/domains` | Custom domains |
| `GET`/`POST` | `/publishers/:name/fediverse` | ActivityPub linking |

## Discovery and timeline

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/timeline` | Aggregated feed, including service events from other LightHouse services |
| `GET` | `/timeline/discovery/profile` | Personalized discovery profile |
| `POST` | `/discovery/feedback` | Interest feedback |
| `GET`/`PUT` | `/discovery/weights` | Discovery weights |
| `POST` | `/autocomplete` | Text autocomplete |
| `POST` | `/translate` | Text translation |
| `POST` | `/scrap/link` | Link preview |

## Stickers, surveys and livestreams

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/stickers` | Sticker search, lookup and packs |
| `GET`/`POST` | `/surveys` | Survey lifecycle (answer, publish, archive, clone, subscribe) |
| `GET`/`POST` | `/livestreams` | Livestream rooms, HLS egress and live chat |
| `POST` | `/livestreams/:id/token` | Playback token |

## ActivityPub

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/.well-known/webfinger` | WebFinger discovery (gateway root) |
| `GET` | `/activitypub/actors/:username` | Actor document (inbox, outbox, followers, following, keys) |
| `POST` | `/activitypub/actors/:username/inbox` | Actor inbox |
| `GET` | `/activitypub/objects/:id` | Federated object |
| `GET` | `/api/activitypub/following`, `/followers`, `/search` | Authenticated federation helpers |
| `GET`/`POST` | `/activitypub/moderation/...` | Admin federation moderation |

## Admin

`/api/admin/posts`, `/api/admin/categories`, `/api/admin/collections` and `/api/admin/fediverse/keys` expose moderation and key-management endpoints for accounts with the matching `admin.*` permissions.
