---
title: 路由与网关
description: 了解 Solar Network API 的路由方式
---

Solar Network 的后端是位于单一网关 **Blade** 之后的一组微服务，因此每个请求都需要同时指明服务和路径。

基本结构为：

```
<BaseURL>/<服务 ID>/<路径>
```

Blade 会把请求以 `/api/<路径>` 转发给对应服务。

```bash
export BASE_URL="https://api.solian.app"
export SERVICE_ID="stargate"
export PATH="/accounts/me"
echo $BASE_URL/$SERVICE_ID$PATH
# https://api.solian.app/stargate/accounts/me
```

## 服务职责

| 服务 ID | 服务 | 职责 |
|---------|------|------|
| `stargate` | Stargate | 认证、账号、OIDC、钱包、领域、签到、成长系统、关系链、工单、NFC、E2EE/MLS |
| `sphere` | Sphere | 帖子、发布者、时间线、标签、合集、问卷、贴图、直播、ActivityPub |
| `messager` | Messager | 聊天室、消息、表情反应、置顶、语音、实时通话 |
| `pulsar` | Pulsar | 播放记录、正在播放、Scrobble、歌词、媒体目录、收藏、Bangumi 同步 |
| `ring` | Metoer | 通知与推送投递（服务名为 `metoer`，网关路径为 `ring`） |
| `drive` | DysonFS | 文件上传、存储、配额、WebDAV、WOPI、S3 |
| `blade` | Blade | 网关、WebSocket、服务发现（不含账号 API） |

!!! note "旧服务名"

    上表中的服务 ID 是 LightHouse 的名称。旧 DysonNetwork 中的 `passport`、`padlock`、`develop` 等服务名**不可路由**。部分部署为 Metoer 保留了 `ring` 别名以兼容旧客户端；身份相关接口请优先使用 `stargate`。

## 特殊路由

少数前缀不遵循 `/<服务>/<路径>` 规则，而是直接挂载在网关上：

| 前缀 | 目标 | 说明 |
|------|------|------|
| `/.well-known/openid-configuration`、`/jwks`、`/webauthn`、`/permissions`、`/error-codes` | Stargate | 公开清单 |
| `/.well-known/webfinger` | Sphere | ActivityPub 发现 |
| `/activitypub`、`/api/activitypub` | Sphere | 联邦 |
| `/pulsar/*` | Pulsar | 直接映射到 Pulsar 的 `/api/*` |
| `/share/*`、`/m/*` | Pulsar | 公开分享页 |
| `/swagger/<服务>/…` | 任意 | 仅当该服务仍挂载 swagger 处理器时可用（DysonFS 可能有，大多数服务没有） |
| `/ws` | Blade | WebSocket 网关 |

## 认证

请求可以通过以下三种方式认证，优先级从高到低：

1. `Authorization: Bearer <access-token>`
2. `AuthToken` Cookie
3. `?tk=<access-token>` 查询参数（用于无法设置请求头的浏览器和 WebSocket 客户端）

只有 Stargate 会在本地校验令牌。其他服务会通过 mTLS gRPC 调用 Stargate 的 `DyAuthService.Authenticate`，并将结果缓存约一小时，因此被撤销的令牌在整个服务集群中最多可能延迟这么久才失效。

## 错误

网关会在请求到达服务前返回自己的 JSON 错误：

```json
{ "code": "ROUTE_NOT_FOUND", "error": "route not found" }
```

| 错误码 | 含义 |
|--------|------|
| `ROUTE_NOT_FOUND` | 第一段路径没有匹配到服务 |
| `SERVICE_UNAVAILABLE` | 服务已注册但没有健康实例 |
| `MAINTENANCE_MODE` | 整个集群或目标服务处于维护模式 |

服务自身也使用 `{"code": "...", "error": "..."}` 格式，错误码见 `GET /.well-known/error-codes`。

## WebSocket

WebSocket 网关由 Blade 提供：

```
wss://api.solian.app/ws?namespace=dev.solsynth.solian&tk=<access-token>
```

- **命名空间（namespace）** 用于隔离连接、在线状态和推送。相同账号和设备在不同命名空间中的连接相互独立。Solian 使用 `dev.solsynth.solian`，其他第一方客户端使用各自的产品 ID。
- **认证**与 HTTP 相同，支持上述三种方式。
- 网关会发送心跳 ping，停止响应的连接会过期。
- 入站数据包默认最大 4 KB（可按命名空间覆盖）。

### 数据包格式

```json
{
  "type": "messages.new",
  "data": { },
  "endpoint": "messager",
  "errorMessage": "可选错误信息",
  "_ack_id": "可选确认 ID"
}
```

| 字段 | 方向 | 说明 |
|------|------|------|
| `type` | 双向 | 数据包类型，如 `messages.new`、`notifications.new`、`ping` |
| `data` | 双向 | 载荷，结构取决于 `type` |
| `endpoint` | 客户端 → 服务端 | 目标服务 ID（`messager`、`sphere` 等），供网关转发 |
| `errorMessage` | 服务端 → 客户端 | 数据包失败时的错误信息 |
| `_ack_id` | 服务端 → 客户端 | 仅出现在需要确认的 `messages.*` 帧上 |

服务端发出的数据包不带 `endpoint`。

### 可接收的事件

| 类别 | 示例 |
|------|------|
| 聊天 | `messages.new`、`messages.update`、`messages.delete`、`messages.delivered`、`messages.pinned`、`messages.reaction.removed`、`messages.placeholder.expired`、`system.member.joined`、`system.member.left`、`system.call.member.joined`、`system.mls.epoch_changed`、`chat.mls_payload_required` |
| 通知 | `notifications.new` |
| 在线状态 | `account.status.updated`、`account.presence.activities.updated` |
| 钱包 | `wallet.transaction.created`、`wallet.transaction.confirmed`、`wallet.transaction.refunded`、`wallet.transaction.expired`、`wallet.pocket.updated`、`wallet.fund.contributed`、`wallet.fund.completed` |
| E2EE | `e2ee.kp.depleted`、`e2ee.group.reset` |
| 会话 | `ping` / `pong` |

### 至少一次投递

当部署开启确认跟踪后，客户端可以按连接选择启用：

1. 连接后发送 `{"type":"session.resume","data":null}` 以重放待处理的 `messages.*` 帧。
2. 对每个携带 `_ack_id` 的帧回复：

```json
{"type":"session.ack","data":{"ack_id":"5f0d1c2e-..."}}
```

确认是幂等的，重复发送旧确认不会有任何效果。`session.resume` 每次最多重放 64 帧，且不会清除待处理记录——只有确认才会清除。因此客户端必须按消息 ID 将 `messages.*` 帧视为幂等。

从未发送 `session.resume` 或 `session.ack` 的连接保持旧的“发后即忘”行为。

## 服务发现与中继

Blade 会将静态服务表与通过 gRPC（`DyServiceDiscoveryService`）上报的实时注册合并。已注册实例优先，健康状态通过 Redis 在所有网关副本之间共享。中继通过网关控制面单独注册，并出现在公开的 `GET /relays` 目录中；客户端按延迟排序后直接连接（TLS 透传，不会在中继终止）。

## 速率限制

网关默认限制为每分钟 120 次请求，并允许少量突发。生产部署可能会调整该值。
