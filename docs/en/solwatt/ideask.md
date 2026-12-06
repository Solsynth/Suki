---
title: Ideask
description: Folders, pages, collections and tasks for workspaces
outline: false
---

# Ideask

**Ideask** is the workspace knowledge and task service. The current backend is organized around **folders, pages and collections** (Notion-style), with tasks, assignees, comments and reminders alongside.

Gateway prefix: `https://api.solian.app/ideask`

::: warning Recent rebuild
Ideask was rebuilt around folders, pages and collections. The older board-centric API and the GitHub App issue sync are retired in the current backend; some clients still show the older board UI and have not migrated yet. Historical permission keys keep the `boards.*` names.
:::

## Folders and pages

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/folders` | List or create folders (nested by `parent_id`) |
| `GET`/`PATCH`/`DELETE` | `/folders/:id` | Folder detail |
| `POST` | `/folders/:id/move` | Move a folder |
| `GET` | `/folders/:id/contents` | Folder contents |
| `GET`/`POST` | `/pages` | List or create pages |
| `GET`/`PATCH`/`DELETE` | `/pages/:id` | Page detail |
| `POST` | `/pages/:id/move` | Move a page |
| `GET`/`PUT` | `/pages/:id/body` | Markdown body |
| `GET` | `/pages/:id/blocks`, `/backlinks`, `/children` | Page structure |
| `GET` | `/workspaces/:id/tree` | Full workspace tree |
| `GET` | `/workspaces/:id/search` | Full-text search |

Pages support visibility (`private` / `workspace`), icons, covers, tags, properties and positions. Bodies are stored as Markdown with a maintained full-text search vector.

## Collections

Collections are typed tables over pages, with an immutable property schema and saved views.

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/collections` | List or create |
| `GET`/`PATCH`/`DELETE` | `/collections/:id` | Collection detail |
| `POST`/`PATCH`/`DELETE` | `/collections/:id/properties[/:propId]` | Property schema |
| `POST` | `/collections/:id/rows` | Add a row |
| `POST` | `/collections/:id/rows/:pageId/move` | Reorder rows |
| `GET`/`POST`/`PATCH`/`DELETE` | `/collections/:id/views[/:viewId]` | Saved views |
| `POST` | `/collections/:id/query` | Query rows |
| `POST` | `/collections/:id/views/:viewId/query` | Query through a view |
| `POST` | `/collections/:id/indexes` | Create an index |

Property types: `text`, `number`, `date`, `select`, `multi_select`, `checkbox`, `url`, `person`, `relation`. View types: table, board, calendar, list. Query filters support `and`/`or`, sorting, grouping, search and pagination.

## Access and sharing

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`PUT`/`DELETE` | `/acl` | Per-resource ACL entries |
| `GET`/`POST`/`DELETE` | `/shares` | Read-only share links |
| `GET` | `/public/shares/:token` | Public share |
| `GET` | `/public/shares/:token/pages/:pageId` | Public page |
| `POST` | `/public/shares/:token/query` | Query a shared collection |

Access levels are reader (25), editor (50), manager (75) and owner (100). Share links can expire and be revoked.

## Tasks

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/workspaces/:id/tasks` | Workspace tasks |
| `GET`/`POST` | `/folders/:id/tasks` | Folder tasks |
| `GET`/`PATCH`/`DELETE` | `/tasks/:taskId` | Task detail |
| `POST` | `/tasks/:taskId/move` | Move a task |
| `POST`/`DELETE` | `/tasks/:taskId/assignees[/:accountId]` | Assignees |
| `GET`/`POST` | `/tasks/:taskId/comments` | Comments |
| `PATCH`/`DELETE` | `/task-comments/:commentId` | Edit or delete a comment |

Tasks carry priority, deadline, tags, attachments, a task key and completion state (completed, skipped, duplicated). A cron every five minutes fires reminders at 24h, 12h, 6h, 3h, 1h, 30m, 15m and 5m before the deadline.

## Realtime

Ideask publishes `ideask.*` packets through the `dev.solsynth.solarwatt` namespace: task created/updated/assigned/reminder, folder/page/collection created/updated/deleted, page body updated, view changes and collection row changes.
