---
title: Flywheel
description: Encrypted cloud saves for workspace apps
outline: false
---

# Flywheel

**Flywheel** stores opaque, client-side-encrypted blobs for workspace apps (for example MaidKit). It never sees plaintext: it keeps bytes, size, SHA-256, immutable revisions, retention policy and metadata-only audit entries.

Gateway prefix: `https://api.solian.app/flywheel`

## Model

- **App settings** — per workspace and app: retention count and event cursor.
- **Blob** — a stable ID with a current revision.
- **Revision** — immutable, numbered `current + 1`, with storage key, size and hash.
- **Audit entry** — action, actor and revision metadata only (no bytes, names or storage keys).

Uploads use optimistic concurrency: `expected_revision = 0` creates a blob, a non-zero value must match the current revision or the upload returns `409 Conflict`. Retention keeps 0–20 prior revisions. The storage budget is half of the workspace plan's storage limit; exceeding it returns `413`.

## API

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/workspaces/:workspaceId/apps` | Apps with saves |
| `GET`/`PATCH` | `/workspaces/:workspaceId/apps/:appId/settings` | Retention and cursor |
| `GET` | `/workspaces/:workspaceId/apps/:appId/blobs` | Blob list |
| `GET` | `/workspaces/:workspaceId/apps/:appId/blobs/:blobId` | Blob metadata |
| `PUT` | `/workspaces/:workspaceId/apps/:appId/blobs/:blobId` | Upload a revision (`multipart/form-data`) |
| `GET` | `.../blobs/:blobId/revisions/:revision` | Revision metadata |
| `GET` | `.../blobs/:blobId/content` | Download (supports `?revision=` and Range) |
| `GET` | `.../apps/:appId/events` | SSE change feed (`?after=`) |
| `GET` | `.../apps/:appId/management/blobs` | Owner inventory |
| `GET` | `.../apps/:appId/management/audit` | Audit log |
| `DELETE` | `.../management/blobs/:blobId` | Owner delete |
| `GET` | `/workspaces/:workspaceId/quota` | Retained bytes and limit |

The SSE feed polls every 15 seconds, re-authorizes on every tick, and emits `event: blob-updated` with only `blob_id` and `revision`.

## Permissions

Workspace permissions: `flywheel.view`, `flywheel.apps.manage`, `flywheel.blobs.manage`, `flywheel.blobs.delete`. Admin permissions: `admin.flywheel.view`, `admin.flywheel.apps.manage`, `admin.flywheel.blobs.delete`, `admin.flywheel.audit.view`.

## Storage and gRPC

Blobs live in S3-compatible storage under `{prefix}/{workspaceId}/{appId}/{blobId}/{revision}-{attempt}.bin`; the per-attempt key prevents a losing writer from deleting the winner's bytes. Maximum blob size defaults to 512 MiB. Flywheel serves `DyQuotaService.GetUsedQuota` and authorizes workspace access through Valve; a missing Valve port fails closed.
