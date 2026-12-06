---
title: DysonFS API
description: File uploads, storage pools, quota, WebDAV, WOPI and S3 gateway
outline: false
---

# DysonFS API

**DysonFS** (service name `drive`) is the file system service: uploads, media processing, previews, storage pools, quota, WebDAV, WOPI and an S3-compatible gateway.

Gateway prefix: `https://api.solian.app/drive`

DysonFS runs in `master`, `worker` and `storage` modes. Only the `master` mode serves the public API described here.

## Files

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/files/:id` | Public file access |
| `GET` | `/files/:id/info` | File metadata |
| `GET` | `/files/:id/url` | Short-lived file URL |
| `GET` | `/files/:id/open` | Open/inline view |
| `GET` | `/files/:id/children` | Folder children |
| `GET` | `/files/:id/breadcrumb` | Folder breadcrumb |
| `GET` | `/files/meta` | Batch metadata |
| `POST` | `/files/folders` | Create a folder |
| `PATCH`/`DELETE` | `/files/:id` | Update or delete |
| `POST` | `/files/:id/restore` | Restore from recycle bin |
| `POST` | `/files/:id/move` | Move a file |
| `GET` | `/files/me`, `/files/shared-with-me` | Own and shared files |
| `GET`/`POST`/`DELETE` | `/files/:id/favorites` | Favorites |
| `GET`/`POST`/`DELETE` | `/files/:id/acl` | Folder ACLs (materialized-path tree) |

## Uploads

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/files/upload/direct` | Single-request multipart upload |
| `POST` | `/files/upload/create` | Create a chunked upload task |
| `POST` | `/files/upload/chunk/:taskId/:index` | Upload a chunk |
| `POST` | `/files/upload/complete/:taskId` | Complete a chunked upload |
| `GET` | `/files/upload/tasks/:taskId` | Upload progress |
| `POST` | `/files/upload/presign` | Presigned storage upload |

Newer clients use presigned S3-compatible uploads so the file body never passes through the API service. See [File Upload](../developers/file-upload.md) for the flow.

## Storage, quota and billing

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/pools` | Storage pools |
| `GET` | `/billing/quota` | Quota summary |
| `GET` | `/billing/usage` | Quota usage |
| `GET` | `/billing/usage/groups` | Usage grouped by purpose |
| `GET` | `/billing/workspaces/:workspaceId/quota` | Workspace quota |
| `GET`/`POST` | `/s3/tokens` | S3-compatible credentials |
| `GET` | `/nodes` | Storage nodes |

Quota is level-based and additionally granted by active quota records and purchases.

## Interop surfaces

| Surface | Path | Description |
|---------|------|-------------|
| WebDAV | `/webdav/*` | WebDAV mount |
| WOPI | `/wopi/files/:id/*` | Office document editing |
| S3 | `/s3/*` | S3-compatible gateway |
| Internal | `/_dfs/{version,identity,auth/validate}` | Service-to-service auth |

## Admin

`/api/admin/storage`, `/api/admin/uploads` and `/api/admin/reanalysis` back the storage console for accounts with the matching permissions.
