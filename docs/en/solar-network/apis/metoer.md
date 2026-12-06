---
title: Metoer API
description: Notifications, push delivery and notification preferences
outline: false
---

# Metoer API

**Metoer** is the notification service (the successor to DysonNetwork.Ring). It stores notifications, delivers push messages and exposes per-topic preferences.

Gateway prefix: `https://api.solian.app/ring` — `ring` is the gateway service name and alias for Metoer, kept so existing clients keep working.

Websocket packet type: `notifications.new`

## Notifications

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/notifications` | List notifications |
| `GET` | `/notifications/count` | Unread count |
| `POST` | `/notifications/all/read` | Mark everything read |
| `GET`/`PUT`/`DELETE` | `/notifications/preferences/:topic` | Per-topic notification preferences |
| `POST` | `/notifications/subscriptions` | Register a push subscription |

## Solar Open Push (SOP)

SOP is the self-hosted, UnifiedPush-style push channel used by the app and desktop clients.

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/notifications/sop/subscription` | Register an SOP token |
| `GET` | `/notifications/sop` | List notifications for a token |
| `GET` | `/notifications/sop/stream` | Server-Sent Events stream for relays |

Push providers supported by Metoer: **FCM**, **APNs**, **UnifiedPush** and **SOP**. Solian registers the `dev.solsynth.solian` app for both `alert` and `voip` topics.

## Topics

Common push topics include:

`messages.new`, `posts.new`, `posts.reactions`, `posts.watch.replies`, `posts.close_friends`, `realm.created`, `realm.joined`, `ticket.created` and `accounts.wellbeing.sleep`.

## Admin

`/admin/notifications`, `/admin/emails` and `/admin/stats` expose delivery observability and email delivery plans for accounts with the matching permissions.
