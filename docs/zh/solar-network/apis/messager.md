---
title: Messager API
description: 聊天室、消息、表情反应、语音与实时通话
outline: false
---

# Messager API

**Messager** 负责聊天：聊天室、私聊、群组、消息、表情反应、置顶、邀请、语音与基于 LiveKit 的通话。它原先从 Sphere 中拆分出来，现在是独立的 LightHouse 服务。

网关前缀：`https://api.solian.app/messager`

WebSocket 端点名：`messager`（发送到网关的数据包中 `endpoint` 字段使用该值，详见[路由](../developers/routing.md)）。

## 聊天室

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/chat` | 聊天摘要与未读数 |
| `POST` | `/chat` | 创建聊天室 |
| `PATCH`/`DELETE` | `/chat/:id` | 修改或删除聊天室 |
| `GET` | `/chat/public/:scope/:chatSlug` | 按作用域与别名获取公开聊天室 |
| `POST` | `/chat/direct` | 创建或打开私聊 |
| `GET` | `/chat/direct/:accountId` | 与指定账号的私聊 |
| `GET`/`POST` | `/chat/:id/members` | 成员、踢出与禁言 |
| `GET`/`POST` | `/chat/:id/invites` | 邀请 |
| `GET`/`POST` | `/chat/:id/groups` | 聊天室分组/文件夹 |

## 消息

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/chat/:id/messages` | 消息历史（游标分页） |
| `POST` | `/chat/:id/messages` | 发送消息 |
| `PATCH`/`DELETE` | `/chat/:id/messages/:messageId` | 编辑或删除消息 |
| `GET` | `/chat/:id/messages/:messageId` | 单条消息 |
| `POST` | `/chat/:id/messages/placeholder` | 发送加密消息占位内容 |
| `POST` | `/chat/:id/sync` | 聊天室增量同步 |
| `POST` | `/chat/sync` | 跨聊天室全局同步 |
| `POST` | `/chat/:id/messages/voice` | 发送语音消息 |
| `GET` | `/chat/:id/voice/:voiceId` | 获取语音 |
| `GET` | `/chat/messages/search` | 搜索消息（通过查询参数限定聊天室） |
| `GET` | `/chat/:id/messages/:messageId/reactions` | 列出表情反应 |
| `POST` | `/chat/:id/messages/:messageId/reactions` | 添加表情反应（请求体中的 `symbol`） |
| `DELETE` | `/chat/:id/messages/:messageId/reactions/:symbol` | 移除表情反应 |
| `GET` | `/chat/:id/pins` | 置顶消息 |
| `POST` | `/chat/:id/pins` | 置顶一条消息 |
| `DELETE` | `/chat/:id/pins/:pinId` | 取消置顶 |

## 讨论串与转发

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/chat/:id/messages/:messageId/thread` | 消息讨论串 |
| `POST` | `/chat/:id/messages/redirect` | 转发消息（请求体中的 `message_ids`） |

对于端到端加密消息，没有 MLS 状态的客户端会收到本地化占位内容以及占位过期事件，而不是密文。

## 通话（LiveKit）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/chat/realtime/:roomId` | 读取进行中的通话 |
| `GET` | `/chat/realtime/:roomId/join` | 获取通话加入令牌 |
| `POST` | `/chat/realtime/:roomId` | 开始通话 |
| `DELETE` | `/chat/realtime/:roomId` | 结束通话 |
| `GET` | `/chat/realtime/:roomId/participants` | 参与者列表 |
| `POST` | `/chat/realtime/:roomId/kick/:accountId` | 移出参与者 |
| `POST` | `/chat/realtime/:roomId/mute/:accountId` / `unmute/:accountId` | 静音或取消静音 |
| `POST` | `/chat/realtime/:roomId/invite/:accountId` | 邀请参与者 |

客户端流程请参阅[实时通话](../developers/realtime-call.md)。

## E2EE / MLS

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/chat/:id/e2ee/enable` | 为聊天室启用端到端加密 |
| `POST` | `/chat/:id/mls/enable` | 为聊天室启用 MLS |

MLS 群组状态本身通过 Stargate 的 `/e2ee/mls/...` 接口管理，Messager 负责分发群组载荷。

## 权限

聊天接口使用 `chat.rooms`、`chat.messages`、`chat.search`、`chat.reactions`、`chat.pins`、`chat.members`、`chat.invites`、`chat.groups`、`chat.e2ee`、`chat.realtime`、`chat.voice`、`chat.realms` 等权限键。实时权限清单位于 `/.well-known/permissions`。
