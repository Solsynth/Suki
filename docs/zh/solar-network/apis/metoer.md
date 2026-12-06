---
title: Metoer API
description: 通知、推送投递与通知偏好
outline: false
---

# Metoer API

**Metoer** 是通知服务（DysonNetwork.Ring 的后继者），负责存储通知、投递推送消息并提供按主题划分的偏好设置。

网关前缀：`https://api.solian.app/ring` —— `ring` 是网关中的服务名，也是 Metoer 的别名，用于兼容现有客户端。

WebSocket 数据包类型：`notifications.new`

## 通知

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/notifications` | 通知列表 |
| `GET` | `/notifications/count` | 未读数 |
| `POST` | `/notifications/all/read` | 全部标记为已读 |
| `GET`/`PUT`/`DELETE` | `/notifications/preferences/:topic` | 按主题的通知偏好 |
| `POST` | `/notifications/subscriptions` | 注册推送订阅 |

## Solar Open Push（SOP）

SOP 是应用和桌面客户端使用的自托管、类 UnifiedPush 推送通道。

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/notifications/sop/subscription` | 注册 SOP 令牌 |
| `GET` | `/notifications/sop` | 按令牌列出通知 |
| `GET` | `/notifications/sop/stream` | 供中继使用的 SSE 流 |

Metoer 支持的推送提供方：**FCM**、**APNs**、**UnifiedPush** 和 **SOP**。Solian 以 `dev.solsynth.solian` 应用注册 `alert` 与 `voip` 两个主题。

## 主题

常见推送主题包括：

`messages.new`、`posts.new`、`posts.reactions`、`posts.watch.replies`、`posts.close_friends`、`realm.created`、`realm.joined`、`ticket.created`、`accounts.wellbeing.sleep`。

## 管理

`/admin/notifications`、`/admin/emails` 与 `/admin/stats` 提供投递可观测性和邮件投递计划，需要对应的管理权限。
