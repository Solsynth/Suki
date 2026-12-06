---
title: Flywheel
description: 工作区应用的加密云存档
outline: false
---

# Flywheel

**Flywheel** 为工作区应用（例如 MaidKit）存储不透明的、客户端加密的 blob。它永远看不到明文：只保存字节、大小、SHA-256、不可变修订、保留策略与仅含元数据的审计记录。

网关前缀：`https://api.solian.app/flywheel`

## 模型

- **应用设置** —— 按工作区与应用：保留数量与事件游标。
- **Blob** —— 稳定 ID 与当前修订。
- **修订** —— 不可变，编号为 `current + 1`，包含存储键、大小与哈希。
- **审计条目** —— 仅包含动作、操作者与修订元数据（不含字节、名称或存储键）。

上传使用乐观并发：`expected_revision = 0` 创建 blob，非零值必须与当前修订一致，否则返回 `409 Conflict`。保留策略保留 0–20 个历史修订。存储预算为工作区套餐上限的一半，超出时返回 `413`。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/workspaces/:workspaceId/apps` | 有存档的应用 |
| `GET`/`PATCH` | `/workspaces/:workspaceId/apps/:appId/settings` | 保留策略与游标 |
| `GET` | `/workspaces/:workspaceId/apps/:appId/blobs` | Blob 列表 |
| `GET` | `/workspaces/:workspaceId/apps/:appId/blobs/:blobId` | Blob 元数据 |
| `PUT` | `/workspaces/:workspaceId/apps/:appId/blobs/:blobId` | 上传修订（`multipart/form-data`） |
| `GET` | `.../blobs/:blobId/revisions/:revision` | 修订元数据 |
| `GET` | `.../blobs/:blobId/content` | 下载（支持 `?revision=` 与 Range） |
| `GET` | `.../apps/:appId/events` | SSE 变更流（`?after=`） |
| `GET` | `.../apps/:appId/management/blobs` | 所有者清单 |
| `GET` | `.../apps/:appId/management/audit` | 审计日志 |
| `DELETE` | `.../management/blobs/:blobId` | 所有者删除 |
| `GET` | `/workspaces/:workspaceId/quota` | 保留字节与上限 |

SSE 流每 15 秒轮询一次，每次都会重新鉴权，并只发送包含 `blob_id` 与 `revision` 的 `event: blob-updated`。

## 权限

工作区权限：`flywheel.view`、`flywheel.apps.manage`、`flywheel.blobs.manage`、`flywheel.blobs.delete`。管理权限：`admin.flywheel.view`、`admin.flywheel.apps.manage`、`admin.flywheel.blobs.delete`、`admin.flywheel.audit.view`。

## 存储与 gRPC

Blob 存放在兼容 S3 的存储中，键为 `{prefix}/{workspaceId}/{appId}/{blobId}/{revision}-{attempt}.bin`；按尝试生成键可以避免落败的写入者删除胜出者的字节。单个 blob 默认上限为 512 MiB。Flywheel 提供 `DyQuotaService.GetUsedQuota`，并通过 Valve 校验工作区访问；Valve 端口缺失时按失败处理。
