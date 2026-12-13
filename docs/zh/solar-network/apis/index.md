---
title: API 参考
description: Solar Network 与 LightBeam 后端各服务的 HTTP API 参考
outline: false
---

# API 参考

本条目下的内容面向开发者，需要一些技术基础才能理解。

::: warning 警告
在开始使用 Solar Network 开发之前，请确保您已充分理解并同意 [Solar Network 开发者协议](https://solsynth.dev/zh/legal/solar-network-dev)
:::

## 本节的组织方式

Solar Network 的后端分为两组 Go 服务。**LightHouse** 负责社交平台，**LightBeam** 负责 SolWatt、Solsynth Express 与 Postal 邮件产品。两组服务共用同一个网关，因此所有接口都位于服务前缀之下：

```
https://api.solian.app/<服务名>/<路径>
```

服务实际收到的是 `/api/<路径>`。路由规则、认证方式和 WebSocket 细节请参阅[路由与网关](../developers/routing.md)。

## 服务一览

| 服务 | 负责内容 | API 参考 |
|------|----------|----------|
| **Stargate** | 账号、认证、OIDC、钱包、领域、签到与日历、成长系统、关系链、工单、NFC、E2EE/MLS | [Stargate API](stargate.md) |
| **Sphere** | 帖子、发布者、时间线、标签、合集、问卷、贴图、直播、ActivityPub | [Sphere API](sphere.md) |
| **Messager** | 聊天室、消息、表情反应、置顶、邀请、语音、实时通话 | [Messager API](messager.md) |
| **Pulsar** | 播放记录、正在播放、Scrobble、歌词、媒体目录、收藏、Bangumi 同步 | [Pulsar API](pulsar.md) |
| **Metoer** | 通知、推送投递（FCM/APNs/SOP）、通知偏好 | [Metoer API](metoer.md) |
| **DysonFS** | 文件上传、存储池、配额、WebDAV、WOPI、S3 网关 | [DysonFS API](filesystem.md) |
| **Blade** | 网关、服务发现、WebSocket 网关、L4 中继 | [Blade API](blade.md) |

## LightBeam 服务

**LightBeam** 运行 SolWatt 的工作区、看板、加密存档与邮件背后的服务，也包括负责应用分发的 Solsynth Express 和负责智能体的 Persona。每个服务都是独立进程，各自使用自己的数据库，Blade 按路径的第一段转发请求。

| 服务 | 负责内容 | 网关前缀 |
|------|----------|----------|
| **Valve** | 工作区、成员、角色、套餐与配额 | `/valve` |
| **Ideask** | 文件夹、页面、合集、任务与评论 | `/ideask` |
| **Flywheel** | 端到端加密的 Blob 修订与审计 | `/flywheel` |
| **Persona** | 智能体定义、会话、运行与 AI 计费 | `/persona` |
| **Solsynth Express** | 市场产品、发布、制品与开发者门户 | `/express` |
| **ElecPostal** | 邮箱、邮件、JMAP 与邮件设置 | `/postal` |

多数服务直接用自己的名字作为网关前缀。ElecPostal 是例外，通过 `/postal` 访问。Solsynth Express 也可以直接从 `https://dx.solsynth.dev/api` 访问。认证方式与 LightHouse 相同：请求携带 Stargate 的 Bearer 令牌，公开路由不需要令牌。

[SolWatt 页面](../../solwatt/index.md)说明每个服务负责什么、权限如何解析，以及各项功能之间的分工。[调试台](playground.md)用来查具体请求：从下拉框选择服务，打开一个操作，就能看到路径参数、请求体 schema 和响应结构。

## 机器可读清单

部分契约以清单形式发布，可以直接获取：

| 清单 | 地址 |
|------|------|
| 权限键 | `https://api.solian.app/.well-known/permissions` |
| 错误码 | `https://api.solian.app/.well-known/error-codes` |
| OpenID 配置 | `https://api.solian.app/.well-known/openid-configuration` |
| OpenID JWKS | `https://api.solian.app/.well-known/jwks` |
| WebAuthn 关联源 | `https://api.solian.app/.well-known/webauthn` |
| 服务中继 | `https://api.solian.app/relays` |

## 交互式调试台

完整文档由 LightHouse 与 LightBeam 的路由注册生成，并嵌入 [API 调试台](playground.md)。其中包含根据 Go 类型解析的请求/响应 schema、共享的错误 schema 以及错误码注册表。

- [API 调试台](playground.md) —— 在浏览器中直接发起请求
- [OpenAPI JSON](/openapi.json) —— 下载机器可读文档
- [错误码](error-codes.md) —— 按分类列出全部注册错误码

`/swagger/<服务>/…` 的运行时 Swagger 仍然处于停用状态。调试台是由本站托管的静态 OpenAPI 文档，由 Suki 仓库中的 `scripts/openapi-gen` 生成；路由或模型变化后需要重新生成。
