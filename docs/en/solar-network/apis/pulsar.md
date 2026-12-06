---
title: Pulsar API
description: Playback tracking, scrobbles, lyrics, media catalog and Bangumi sync
outline: false
---

# Pulsar API

**Pulsar** powers the media tracking features shown in Solian as **Solink**: now-playing presence, scrobbles, reviews, lyrics, collections, year-in-review and Bangumi/Steam integrations.

Gateway prefix: `https://api.solian.app/pulsar` — this one is special: Blade maps `/pulsar/*` to Pulsar's `/api/*` directly (not `/api/<path>`).

Public share pages are also served at `/share/...` and `/m/...`.

## Sessions and presence

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/sessions/now-playing` | Read or publish now-playing |
| `POST` | `/sessions/pause`, `/sessions/end` | Pause or end playback |
| `GET` | `/sessions/active` | Active sessions |
| `GET` | `/users/:identifier/now-playing` | Public now-playing for an account |
| `GET` | `/presence/friends/activities` | Friends' current activities |

## Scrobbles and reviews

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/scrobbles` | Record a play |
| `GET` | `/history` | Own listening history |
| `DELETE` | `/scrobbles/:id` | Delete a scrobble |
| `GET` | `/users/:identifier/history` | Public listening history |
| `GET`/`POST` | `/reviews` | Reviews and ratings |
| `GET` | `/reviews/stats`, `/reviews/me` | Review statistics |

Automatic scrobbling triggers at 50% of the track or after 240 seconds, whichever the deployment configures.

## Catalog and metadata

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/catalog` | Media catalog search and creation |
| `GET` | `/metadata/:id` | Work metadata |
| `GET` | `/metadata/search` | Metadata search |
| `PUT` | `/scrobbles/:id/link` | Link a scrobble to a catalog work |
| `POST` | `/scrobbles/batch-link` | Batch linking |
| `GET` | `/m/:id` | Public share page data |
| `GET` | `/metadata/:id/scrobbles` | Scrobbles for a work |

Metadata upstreams include MusicBrainz, AniList, Steam, Bangumi and TMDB.

## Lyrics

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/lyrics/:id` | Lyrics for a work |
| `GET` | `/lyrics/catalog`, `/lyrics/suggestions` | Shared lyric catalog |
| `PUT` | `/lyrics` | Contribute lyrics |
| `POST` | `/lyrics/translate` | Translate lyrics via the Persona AI service |
| `GET` | `/lyrics/lrclib/get`, `/lyrics/lrclib/search` | LRCLIB proxy |

## Collections and library

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/collections` | Playlists and collections |
| `POST`/`PATCH`/`DELETE` | `/collections/:id/items` | Manage items |
| `GET` | `/users/:identifier/shelves` | Public shelves |
| `GET`/`PUT`/`DELETE` | `/collections/favourites` | Favourites |
| `GET` | `/library` | Mirror of the GroovyBox library |
| `GET`/`POST` | `/sync/keys` | Reusable sync API keys |
| `POST` | `/sync/content`, `/sync/status` | SyncYomi-compatible sync |

## Bangumi, Apple Music and stats

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`PATCH` | `/bangumi/connection` | Bangumi account link |
| `POST` | `/bangumi/sync` | Trigger collection sync |
| `GET` | `/apple-music/developer-token` | Apple Music developer token |
| `GET` | `/stats`, `/users/:identifier/stats` | Listening statistics |
| `GET` | `/rewind/:year` | Year-in-review |
| `GET` | `/activities` | Activity feed |
