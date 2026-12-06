---
title: Express
description: 应用分发、市场与开发者门户
outline: false
---

# Express

**Express**（DistributionCenter）是 Solsynth 应用的发布控制面与市场。它保存发布者名下的商品、通道、发布与产物，提供更新检查、评论与开发者门户，并把发布同步到 GitHub、GitLab、Gitea 与 webhook。

基础地址：默认 `https://dx.solsynth.dev/api`，也可以通过网关 `https://api.solian.app/express/...` 访问。

## 商品与发布

- 商品属于一个 Sphere 发布者，拥有发布者作用域内的 slug、本地化名称/描述、图标、背景与预览图。
- 内置通道：`stable`、`beta`、`nightly`、`rolling`；商品可以添加自定义通道。
- 发布状态为 `draft`、`published` 或 `yanked`；一个发布可以属于多个通道。
- 产物保存 S3 对象键或外部下载地址，以及平台、架构、MIME 类型、大小与哈希。

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/products/:productID` | 商品详情 |
| `GET` | `/products/:productID/releases` | 公开的发布 |
| `GET` | `/products/:productID/channels` | 通道 |
| `POST` | `/publishers/:publisherName/products` | 创建商品 |
| `POST` | `/products/:productID/artifacts/upload-url` | 预签名产物上传 |
| `POST` | `/products/:productID/releases` | 创建发布 |
| `POST` | `/products/:productID/releases/:releaseID/artifacts` | 关联产物 |
| `POST` | `/products/:productID/releases/:releaseID/publish` | 发布 |
| `POST` | `/products/:productID/releases/:releaseID/yank` | 撤回 |
| `GET` | `/artifacts/:artifactID/download` | 计数并跳转到产物 |

## 更新检查

```
GET /products/:productID/update?current_version=...&os=...&architecture=...&channel=...
```

通道、平台与架构必须完全匹配，不会隐式回退。响应返回严格大于 `current_version` 的最新已发布版本；当前版本未知时返回最新的匹配发布。检查会记录为遥测数据。

## 保留策略

默认每个通道保留最新三个已发布版本的产物。通道可以降低该值或关闭清理。草稿产物与已撤回发布的产物会在 14 天后删除。元数据会保留，产物报告 `expired: true`；外部下载地址永远不会被删除。

## 评论

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/products/:productID/reviews` | 评论列表 |
| `GET`/`PUT`/`DELETE` | `/products/:productID/reviews/mine` | 自己的评论 |
| `POST` | `/products/:productID/reviews` | 创建评论 |
| `PUT`/`DELETE` | `/products/:productID/reviews/:reviewID/reply` | 发布者回复 |

每个账号对每个商品只能有一条评论，评分 1–5，包含评论内容与作者快照。

## 发布同步

发布者可以连接仓库并镜像发布元数据：

```
GET/POST/PUT/DELETE /publishers/:publisherName/sync/connections
GET  /publishers/:publisherName/sync/github/status
GET  /api/sync/github/callback
GET/POST/PUT/DELETE /products/:productID/sync/links
POST /products/:productID/sync/links/:linkID/redeliver
GET  /products/:productID/sync/tags|commits
POST /products/:productID/sync/changelog
```

目标包括 GitHub、GitLab、Gitea 与 webhook。同步密钥使用 32 字节密钥封存；投递使用持久化 outbox 与指数退避。

## 开发者门户

Express 托管开发者门户：开发者、自定义应用与密钥、机器人与 API 密钥、小程序以及应用商品。

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/developers`、`/developers/:name` | 开发者 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/apps[/:appId]` | 自定义应用 |
| `GET`/`POST`/`DELETE` | `/private/apps/:appId/secrets[/:id]` | 应用密钥 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/bots[/:botId]` | 机器人 |
| `GET`/`POST`/`DELETE` | `/private/bots/:botId/keys[/:keyId]` | 机器人密钥 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/miniapps[/:id]` | 小程序 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/private/apps/:appId/products[/:productId]` | 应用商品 |
| `GET` | `/custom-apps`、`/miniapps`、`/bots/:botId` | 公开开发者接口 |

## CLI

`express` CLI 覆盖认证、商品、通道、发布、产物、更新检查、上传密钥与同步：

```bash
express auth login
express product create
express release create --product <id> --version 1.2.3
express artifact upload --product <id> --release <id> --file app.msix
express release publish --product <id> --release <id>
express update check --product <id> --current 1.2.2 --os windows --arch x86_64
```

可以通过 `--base-url`、`DISTRIBUTION_API_URL` 或 `DISTRIBUTION_BASE_URL` 配置基础地址。凭据保存在平台配置目录中。

## 端口与认证

- HTTP `:8080`，gRPC `:9090`（与 Postal 同机部署时需要改其中一个）。
- Bearer 令牌由 Stargate 校验；发布者路由还需要 Sphere 发布者成员身份与细粒度权限，例如 `distribution.releases.publish`。
- Express 通过 gRPC 提供 `DyCustomAppService` 与 `distribution` 能力。
