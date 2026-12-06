---
title: 在线状态与动态
description: "Solar Network 会记录两类在线状态：账号状态（例如「工作中」「休息中」这样的短标签）和动态（账号正在做什么，例如正在播放的曲目或游戏会话）。"
---

# 在线状态与动态

Solar Network 会记录两类在线状态：**账号状态**（例如「工作中」「休息中」这样的短标签）和**动态**（账号正在做什么，例如正在播放的曲目或游戏会话）。

## 账号状态

**服务：** Stargate — `/stargate/accounts/...`

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/accounts/me/statuses` | 当前状态，包含你的设备信息 |
| `PATCH` | `/accounts/me/statuses` | 更新状态 |
| `POST` | `/accounts/me/statuses` | 创建状态 |
| `DELETE` | `/accounts/me/statuses` | 清除状态 |
| `GET` | `/accounts/:name/statuses` | 其他账号的公开状态 |

请求体：

```json
{
  "attitude": "positive",
  "type": "default",
  "is_automated": false,
  "label": "正在写文档",
  "symbol": "✍️",
  "app_identifier": "dev.solsynth.solian",
  "icon_id": null,
  "background_id": null,
  "meta": {},
  "cleared_at": null
}
```

| 字段 | 说明 |
|------|------|
| `attitude` | `positive`、`negative` 或 `neutral` |
| `type` | 客户端识别的状态分类 |
| `is_automated` | 由客户端或集成设置（而非用户本人）时为 `true` |
| `label` / `symbol` | 头像旁显示的短文本与表情 |
| `app_identifier` | 设置该状态的应用 |
| `icon_id` / `background_id` | 可选的图案引用 |
| `cleared_at` | 可选的过期时间 |

更新需要 `accounts.statuses.update`，创建需要 `accounts.statuses.create`。

## 动态（正在播放）

LightHouse 中动态已迁移到 **Pulsar**。`account.presence.activities.updated` WebSocket 事件仍会通知变化，但数据来自媒体会话：

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/pulsar/sessions/now-playing` | 读取或上报正在播放 |
| `POST` | `/pulsar/sessions/pause` / `/sessions/end` | 暂停或结束播放 |
| `GET` | `/pulsar/users/:identifier/now-playing` | 账号的公开正在播放 |
| `GET` | `/pulsar/presence/friends/activities` | 你关注的账号的动态 |

## 动态图案

账号可以上传一张小图来装饰当前动态：

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/stargate/presence/artworks` | 上传图案（按哈希去重） |
| `GET` | `/stargate/presence/artworks/:hash` | 获取图案内容 |

上传需要 `presences.artwork.manage` 权限。

## 实时事件

| 事件 | 含义 |
|------|------|
| `account.status.updated` | 账号状态发生变化 |
| `account.presence.activities.updated` | 账号的动态发生变化（例如换了曲目） |

两者都通过 Blade WebSocket 网关投递。事件只表示发生变化，客户端收到后应重新获取状态或动态数据。

## 在线状态来源

部署可以扫描外部来源并镜像为状态：

- **Steam** — `POST /stargate/admin/accounts/presences/steam/scan`（另有 `/scan/:name` 与 `/scan-by-steam-id/:steamId`）

扫描需要 `presences.scan` 权限，面向服务器的定时任务，而不是客户端。
