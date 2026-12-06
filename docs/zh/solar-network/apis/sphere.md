---
title: Sphere API
description: 帖子、发布者、时间线、问卷、贴图、直播与 ActivityPub
outline: false
---

# Sphere API

**Sphere** 是社群服务：帖子、发布者、时间线、标签、合集、问卷、贴图、直播以及 ActivityPub 联邦。

网关前缀：`https://api.solian.app/sphere`

这些路径在服务端会以 `/api/...` 接收；ActivityPub 与 `.well-known/webfinger` 也挂载在网关根路径，详见[路由](../developers/routing.md)。

## 帖子

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/posts` | 时间线列表（支持 `mode=personalized\|hot\|latest`、筛选与游标） |
| `GET` | `/posts/featured` | 精选帖子 |
| `GET` | `/posts/drafts`、`/posts/bookmarks` | 当前账号的草稿与书签 |
| `GET` | `/posts/:id` 或 `/posts/:id/:slug` | 帖子详情 |
| `GET` | `/posts/:id/replies` | 回复（含精选、置顶与楼中楼变体） |
| `GET` | `/posts/:id/thread`、`/chain` | 讨论串与帖子链 |
| `POST` | `/posts` | 发布帖子 |
| `PATCH`/`DELETE` | `/posts/:id` | 修改或删除帖子 |
| `POST` | `/posts/:id/reactions` | 添加或更改表情反应 |
| `POST` | `/posts/:id/bookmark`、`/pin` | 收藏或置顶 |
| `POST` | `/posts/:id/awards` | 使用钱包打赏帖子 |
| `GET`/`POST` | `/posts/:id/sponsor` | 赞助帖子竞价 |
| `GET` | `/posts/:id/analytics` | 帖子分析 |

## 分类与合集

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/posts/tags`、`/posts/categories` | 标签与分类 |
| `POST` | `/posts/tags/:slug/claim` / `release` | 认领或释放标签所有权 |
| `GET`/`POST` | `/publishers/:name/collections` | 发布者合集 |
| `POST` | `/publishers/:name/collections/:id/subscribe` | 订阅合集 |

## 发布者

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/publishers` | 搜索与创建发布者 |
| `GET`/`PATCH`/`DELETE` | `/publishers/:name` | 发布者详情与设置 |
| `GET`/`POST` | `/publishers/:name/members` | 成员与角色 |
| `GET`/`POST` | `/publishers/:name/subscribe` | 订阅与申请 |
| `GET` | `/publishers/:name/rating` | 发布者评分 |
| `GET` | `/publishers/:name/stats`、`/heatmap` | 发布者统计 |
| `GET`/`POST` | `/publishers/:name/domains` | 自定义域名 |
| `GET`/`POST` | `/publishers/:name/fediverse` | ActivityPub 绑定 |

## 发现与时间线

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/timeline` | 聚合动态，包含来自其他 LightHouse 服务的服务事件 |
| `GET` | `/timeline/discovery/profile` | 个性化发现档案 |
| `POST` | `/discovery/feedback` | 兴趣反馈 |
| `GET`/`PUT` | `/discovery/weights` | 发现权重 |
| `POST` | `/autocomplete` | 文本自动补全 |
| `POST` | `/translate` | 文本翻译 |
| `POST` | `/scrap/link` | 链接预览 |

## 贴图、问卷与直播

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/stickers` | 贴图搜索、查询与贴图包 |
| `GET`/`POST` | `/surveys` | 问卷生命周期（回答、发布、归档、克隆、订阅） |
| `GET`/`POST` | `/livestreams` | 直播间、HLS 推流与直播聊天 |
| `POST` | `/livestreams/:id/token` | 播放令牌 |

## ActivityPub

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/.well-known/webfinger` | WebFinger 发现（网关根路径） |
| `GET` | `/activitypub/actors/:username` | Actor 文档（inbox、outbox、followers、following、密钥） |
| `POST` | `/activitypub/actors/:username/inbox` | Actor 收件箱 |
| `GET` | `/activitypub/objects/:id` | 联邦对象 |
| `GET` | `/api/activitypub/following`、`/followers`、`/search` | 需认证的联邦辅助接口 |
| `GET`/`POST` | `/activitypub/moderation/...` | 管理员联邦审核 |

## 管理

`/api/admin/posts`、`/api/admin/categories`、`/api/admin/collections` 与 `/api/admin/fediverse/keys` 提供需要对应 `admin.*` 权限的审核与密钥管理接口。
