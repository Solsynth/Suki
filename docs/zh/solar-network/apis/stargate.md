---
title: Stargate API
description: 账号、认证、钱包、领域、签到、成长与身份服务
outline: false
---

# Stargate API

**Stargate** 是身份与账号服务，整合了旧 DysonNetwork 技术栈中 Passport、Padlock 和 Wallet 的职责。

网关前缀：`https://api.solian.app/stargate`

认证方式：`Authorization: Bearer <token>`，同时也接受 `AuthToken` Cookie 或 `?tk=` 查询参数（用于 WebSocket 和浏览器场景，详见[路由](../developers/routing.md)）。

## 认证

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/auth/challenge` | 使用身份标识和验证因素开始登录挑战 |
| `GET` | `/auth/challenge/:id` | 查看待处理的登录挑战 |
| `GET` | `/auth/challenge/:id/factors` | 列出挑战可用的验证因素 |
| `POST` | `/auth/challenge/:id/factors/:factorId` | 为验证因素请求验证码（如发送邮件验证码） |
| `PATCH` | `/auth/challenge/:id` | 提交挑战响应并完成登录 |
| `POST` | `/auth/challenge/:id/approve` / `decline` | 在其他设备上批准或拒绝登录 |
| `POST` | `/auth/passkey/start` | 开始 WebAuthn 验证 |
| `POST` | `/auth/passkey/:id/complete` | 完成通行密钥登录 |
| `POST` | `/auth/token` | 用挑战或刷新令牌换取令牌 |
| `POST` | `/auth/refresh` | 刷新访问令牌 |
| `POST` | `/auth/logout` | 注销当前会话 |
| `POST` | `/auth/sudo` | 为敏感操作提升会话权限 |
| `POST` | `/auth/handoff/token` | 兑换跨域交接码 |
| `POST` | `/auth/qr/generate` | 生成二维码登录码 |
| `GET` | `/auth/qr/:id` | 轮询二维码登录状态 |
| `POST` | `/auth/qr/:id/scan` / `approve` / `decline` | 在已登录设备上处理二维码登录 |
| `GET` | `/auth/captcha` | 获取人机验证配置 |
| `POST` | `/auth/captcha` | 验证人机验证响应 |
| `POST` | `/auth/recover` | 使用恢复码找回账号 |

## OIDC 提供方

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/auth/open/authorize` | 授权端点（`id.solian.app` 使用） |
| `POST` | `/auth/open/token` | 令牌端点 |
| `GET` | `/auth/open/userinfo` | 用户信息端点 |
| `POST` | `/auth/open/device/code` | 设备授权码流程 |
| `GET` | `/auth/open/device/:userCode` | 查看设备码状态 |
| `POST` | `/auth/open/device/:userCode/approve` / `decline` | 批准或拒绝设备授权 |

第三方登录提供方（Google、Apple、Microsoft、Steam、Discord、GitHub、Afdian、Twitter、Last.fm、Bangumi）位于 `/auth/providers`、`/auth/login/:provider` 和 `/auth/callback/:provider`。

## 账号与资料

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`PATCH`/`DELETE` | `/accounts/me` | 读取、修改或删除当前账号 |
| `GET`/`PATCH` | `/accounts/me/profile` | 当前账号资料 |
| `GET` | `/accounts/:name` | 按名称获取公开资料 |
| `GET` | `/accounts/id/:id` | 按 ID 获取公开资料 |
| `GET` | `/accounts/search` | 搜索账号 |
| `GET` | `/accounts/:name/followers` / `following` | 社交关系 |
| `GET`/`POST`/`DELETE` | `/relationships...` | 好友、关注、屏蔽、静音、密友与请求 |
| `GET` | `/accounts/me/statuses` | 在线状态与动态 |

## 安全

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/factors` | 列出或添加验证因素 |
| `POST` | `/factors/password`、`/factors/passkey` | 添加密码或通行密钥 |
| `POST` | `/factors/:id/enable` / `disable` | 启用或停用验证因素 |
| `GET` | `/sessions` | 活跃会话列表 |
| `DELETE` | `/sessions/:id` | 撤销会话 |
| `GET` | `/devices` | 已知设备列表 |
| `GET`/`POST` | `/contacts` | 用于验证的联系方式 |
| `GET` | `/authorized-apps`、`/api-keys` | OAuth 应用与个人 API 密钥 |

## 钱包与账单

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/wallets` | 列出或创建钱包 |
| `GET` | `/wallets/balance` | 当前余额 |
| `GET` | `/wallets/transactions` | 交易记录 |
| `POST` | `/wallets/exchange` | 在货币之间兑换（`points`、`golds`） |
| `POST` | `/wallets/transfer` | 钱包间转账 |
| `GET`/`POST` | `/wallets/funds` | 众筹 |
| `GET`/`POST` | `/orders` | 订单与支付状态 |
| `GET`/`POST` | `/subscriptions` | 订阅目录、开通与取消 |
| `GET`/`POST` | `/subscriptions/gifts` | 购买、赠送与兑换订阅 |
| `GET` | `/wallet-products/catalog` | 可购买商品目录 |

## 领域

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/realms` | 列出或创建领域 |
| `GET`/`PATCH`/`DELETE` | `/realms/:slug` | 领域详情 |
| `GET`/`POST` | `/realms/:slug/members` | 成员管理 |
| `GET`/`POST` | `/realms/:slug/boosts` | Boost 与排行榜 |
| `GET`/`POST` | `/realms/:slug/permissions/roles` | 角色权限 |
| `GET` | `/realms/:slug/posts/moderation-logs` | 管理记录 |

## 签到、日历与成长

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/accounts/me/check-in` | 查看今日签到或执行签到 |
| `GET`/`POST` | `/accounts/me/calendar/events` | 日历事件 |
| `GET` | `/accounts/me/calendar/merged` | 合并日历 |
| `GET` | `/notable-days` | 公开特殊日历 |
| `GET` | `/fortune`、`/fortune/random` | 每日运势 |
| `GET` | `/accounts/me/progression/achievements` | 成就与统计 |
| `GET` | `/accounts/me/progression/quests` | 任务 |
| `GET` | `/accounts/me/badges`、`/leveling`、`/credits` | 徽章、等级与社会信用 |

## 通行证、工单与 NFC

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/accounts/me/passbook/member` | Apple Wallet 会员卡 |
| `GET`/`POST` | `/passkit/v1/...` | Apple Wallet Web Service 协议 |
| `GET`/`POST` | `/tickets` | 支持工单与消息 |
| `GET`/`POST`/`DELETE` | `/nfc` | NFC 标签与实体通行证 |
| `GET` | `/accounts/me/punishments` | 处罚记录 |

## E2EE / MLS

| 方法 | 路径 | 说明 |
|------|------|------|
| `PUT` | `/e2ee/mls/devices/me/kps` | 发布当前设备的密钥包 |
| `GET` | `/e2ee/mls/kp/status` | 密钥包状态 |
| `GET` | `/e2ee/mls/users/:accountId/ready` | 检查用户是否有可用设备 |
| `POST` | `/e2ee/mls/groups/:groupId/bootstrap` | 创建 MLS 群组 |
| `POST` | `/e2ee/mls/groups/:groupId/commit` | 提交群组变更 |
| `POST` | `/e2ee/mls/groups/:groupId/welcome/fanout` | 分发 Welcome 消息 |
| `POST` | `/e2ee/mls/messages/fanout` | 分发加密消息 |
| `GET` | `/e2ee/mls/envelopes/pending` | 当前设备的待处理信封 |
| `POST` | `/e2ee/mls/envelopes/:envelopeId/ack` | 确认信封 |
| `POST` | `/e2ee/mls/devices/:deviceId/revoke` | 吊销设备（需要 sudo） |
| `POST` | `/e2ee/mls/groups/:groupId/reset` | 重置群组 |
