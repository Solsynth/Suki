---
title: DysonFS API
description: 文件上传、存储池、配额、WebDAV、WOPI 与 S3 网关
outline: false
---

# DysonFS API

**DysonFS**（服务名 `drive`）是文件系统服务：上传、媒体处理、预览、存储池、配额、WebDAV、WOPI 以及兼容 S3 的网关。

网关前缀：`https://api.solian.app/drive`

DysonFS 以 `master`、`worker` 和 `storage` 三种模式运行，只有 `master` 模式提供这里描述的公开 API。

## 文件

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/files/:id` | 公开文件访问 |
| `GET` | `/files/:id/info` | 文件元数据 |
| `GET` | `/files/:id/url` | 短期文件地址 |
| `GET` | `/files/:id/open` | 打开/内联查看 |
| `GET` | `/files/:id/children` | 文件夹子项 |
| `GET` | `/files/:id/breadcrumb` | 文件夹路径 |
| `GET` | `/files/meta` | 批量元数据 |
| `POST` | `/files/folders` | 创建文件夹 |
| `PATCH`/`DELETE` | `/files/:id` | 修改或删除 |
| `POST` | `/files/:id/restore` | 从回收站恢复 |
| `POST` | `/files/:id/move` | 移动文件 |
| `GET` | `/files/me`、`/files/shared-with-me` | 自己的文件与共享文件 |
| `GET`/`POST`/`DELETE` | `/files/:id/favorites` | 收藏 |
| `GET`/`POST`/`DELETE` | `/files/:id/acl` | 文件夹 ACL（物化路径树） |

## 上传

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/files/upload/direct` | 单请求 multipart 上传 |
| `POST` | `/files/upload/create` | 创建分片上传任务 |
| `POST` | `/files/upload/chunk/:taskId/:index` | 上传分片 |
| `POST` | `/files/upload/complete/:taskId` | 完成分片上传 |
| `GET` | `/files/upload/tasks/:taskId` | 上传进度 |
| `POST` | `/files/upload/presign` | 预签名存储上传 |

新客户端使用预签名 S3 兼容上传，文件内容不再经过 API 服务。流程请参阅[文件上传](../developers/file-upload.md)。

## 存储、配额与计费

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/pools` | 存储池 |
| `GET` | `/billing/quota` | 配额摘要 |
| `GET` | `/billing/usage` | 配额用量 |
| `GET` | `/billing/usage/groups` | 按用途分组的用量 |
| `GET` | `/billing/workspaces/:workspaceId/quota` | 工作区配额 |
| `GET`/`POST` | `/s3/tokens` | S3 兼容凭据 |
| `GET` | `/nodes` | 存储节点 |

配额按等级计算，并在其基础上叠加生效的配额记录与购买额度。

## 互操作接口

| 接口 | 路径 | 说明 |
|------|------|------|
| WebDAV | `/webdav/*` | WebDAV 挂载 |
| WOPI | `/wopi/files/:id/*` | Office 文档编辑 |
| S3 | `/s3/*` | 兼容 S3 的网关 |
| 内部 | `/_dfs/{version,identity,auth/validate}` | 服务间认证 |

## 管理

`/api/admin/storage`、`/api/admin/uploads` 与 `/api/admin/reanalysis` 支撑存储控制台，需要对应的管理权限。
