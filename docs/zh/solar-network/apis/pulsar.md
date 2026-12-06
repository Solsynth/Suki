---
title: Pulsar API
description: 播放记录、Scrobble、歌词、媒体目录与 Bangumi 同步
outline: false
---

# Pulsar API

**Pulsar** 支撑 Solian 中名为 **Solink** 的媒体追踪功能：正在播放状态、Scrobble、评价、歌词、收藏、年度回顾，以及 Bangumi/Steam 集成。

网关前缀：`https://api.solian.app/pulsar` —— 这一项比较特殊：Blade 会把 `/pulsar/*` 直接映射到 Pulsar 的 `/api/*`（而不是 `/api/<路径>`）。

公开分享页还会通过 `/share/...` 和 `/m/...` 提供。

## 会话与在线状态

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/sessions/now-playing` | 读取或上报正在播放 |
| `POST` | `/sessions/pause`、`/sessions/end` | 暂停或结束播放 |
| `GET` | `/sessions/active` | 活跃会话 |
| `GET` | `/users/:identifier/now-playing` | 账号的公开正在播放 |
| `GET` | `/presence/friends/activities` | 好友当前动态 |

## Scrobble 与评价

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/scrobbles` | 记录一次播放 |
| `GET` | `/history` | 自己的收听历史 |
| `DELETE` | `/scrobbles/:id` | 删除记录 |
| `GET` | `/users/:identifier/history` | 公开收听历史 |
| `GET`/`POST` | `/reviews` | 评价与评分 |
| `GET` | `/reviews/stats`、`/reviews/me` | 评价统计 |

自动 Scrobble 会在曲目播放到 50% 或超过 240 秒时触发（以部署配置为准）。

## 目录与元数据

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/catalog` | 媒体目录搜索与创建 |
| `GET` | `/metadata/:id` | 作品元数据 |
| `GET` | `/metadata/search` | 元数据搜索 |
| `PUT` | `/scrobbles/:id/link` | 将记录关联到目录作品 |
| `POST` | `/scrobbles/batch-link` | 批量关联 |
| `GET` | `/m/:id` | 公开分享页数据 |
| `GET` | `/metadata/:id/scrobbles` | 作品的 Scrobble |

元数据上游包括 MusicBrainz、AniList、Steam、Bangumi 和 TMDB。

## 歌词

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/lyrics/:id` | 作品歌词 |
| `GET` | `/lyrics/catalog`、`/lyrics/suggestions` | 共享歌词目录 |
| `PUT` | `/lyrics` | 投稿歌词 |
| `POST` | `/lyrics/translate` | 通过 Persona AI 服务翻译歌词 |
| `GET` | `/lyrics/lrclib/get`、`/lyrics/lrclib/search` | LRCLIB 代理 |

## 收藏与资料库

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/collections` | 播放列表与收藏 |
| `POST`/`PATCH`/`DELETE` | `/collections/:id/items` | 管理条目 |
| `GET` | `/users/:identifier/shelves` | 公开陈列架 |
| `GET`/`PUT`/`DELETE` | `/collections/favourites` | 收藏 |
| `GET` | `/library` | GroovyBox 资料库镜像 |
| `GET`/`POST` | `/sync/keys` | 可复用的同步 API 密钥 |
| `POST` | `/sync/content`、`/sync/status` | 兼容 SyncYomi 的同步 |

## Bangumi、Apple Music 与统计

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`PATCH` | `/bangumi/connection` | Bangumi 账号绑定 |
| `POST` | `/bangumi/sync` | 触发收藏同步 |
| `GET` | `/apple-music/developer-token` | Apple Music 开发者令牌 |
| `GET` | `/stats`、`/users/:identifier/stats` | 收听统计 |
| `GET` | `/rewind/:year` | 年度回顾 |
| `GET` | `/activities` | 动态 |
