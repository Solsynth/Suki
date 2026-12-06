---
title: Postal
description: Solar Network 邮件（ElecPostal）
outline: false
---

# Postal

**Postal** 是 Solar Network 的邮件产品，后端为 **ElecPostal**：一个完整的邮件服务，提供邮箱、JMAP/IMAP/POP3/SMTP、垃圾邮件与发件人认证、自定义域名与配额。它支撑 SolWatt 的邮件标签页、`termian mail` 以及网页邮箱控制台。

网关前缀：`https://api.solian.app/postal`

## 邮箱

每个邮箱都属于一个工作区；个人邮件投递到账号的个人工作区。套餐限制工作区可拥有的邮箱与自定义域名数量（免费 1 / Pro 3 / 企业 10 个邮箱；免费 0 / Pro 1 / 企业 3 个域名）。

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/mailboxes` | 列出邮箱（`workspace_id`） |
| `POST` | `/mailboxes` | 创建邮箱 |
| `POST` | `/mailboxes/:id/read-all` | 将邮箱全部标记已读 |
| `GET` | `/mailboxes/:id/emails` | 邮箱中的邮件 |
| `GET` | `/mailboxes/:id/threads` | 邮箱中的会话 |
| `GET` | `/mailboxes/:id/stats` | 邮箱统计 |
| `GET` | `/mailboxes/:id/quota` | 配额用量 |
| `DELETE` | `/mailboxes/:id/trash` | 清空废纸篓 |

## 邮件

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/emails` | 账号级邮件列表 |
| `GET` | `/emails/:id` | 邮件详情，包含 SPF/DKIM/DMARC 与垃圾邮件判定 |
| `POST` | `/emails` | 发送邮件 |
| `GET` | `/emails/:id/eml` | 下载原始 `.eml` |
| `GET` | `/emails/:id/attachments/:attachmentID` | 下载附件 |
| `POST` | `/emails/:id/resend` | 重新发送 |
| `DELETE` | `/emails/:id` / `/permanent` | 移入废纸篓或永久删除 |
| `POST` | `/emails/:id/read`、`/unread`、`/star`、`/unstar` | 标记 |
| `POST` | `/emails/:id/move`、`/spam`、`/not-spam` | 整理 |
| `GET` | `/threads`、`/threads/:id` | 会话视图 |

文件夹使用固定的六个命名空间：`INBOX`、`Sent`、`Drafts`、`Spam`、`Trash`、`Archive`。标签在 IMAP、JMAP 与 REST API 之间共享。

## 地址与规则

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST`/`DELETE` | 邮箱下的 `/aliases` | 发件别名 |
| `GET`/`POST`/`DELETE` | 邮箱下的 `/forwarding` | 按别名转发 |
| `GET`/`POST`/`DELETE` | `/blocklist` | 屏蔽发件人 |
| `GET`/`POST`/`DELETE` | `/labels` | 标签 |
| `GET`/`POST` | `/custom-domains` | 自定义发件域名（SES） |
| `POST` | `/custom-domains/:id/refresh` | 重新检查 DNS |
| `POST` | `/import` | 导入 `.eml`/`.mbox` |
| `GET`/`PATCH` | `/settings/notifications` | 邮件通知设置 |

自定义域名会保存验证与 DKIM 状态、MAIL FROM 配置、DNS 记录与校验状态。密钥不会被存储；AWS 凭据来自 SDK 凭据链。

## 协议

| 协议 | 端点 |
|------|------|
| JMAP 会话 | `GET /.well-known/jmap`、`GET /jmap/session` |
| JMAP API | `POST /jmap/api` |
| JMAP blob | `POST /jmap/upload/:accountId`、`GET /jmap/download/:accountId/:blobId/:name` |
| IMAP | `:143`（STARTTLS）或 `:993`（隐式 TLS） |
| POP3 | `:110`（STARTTLS）或 `:995`（隐式 TLS） |
| SMTP 提交 | `:587`（STARTTLS）或 `:465`（隐式 TLS） |
| SMTP MX | `:25` |

JMAP 支持 `Mailbox/get`、`Email/get|query|set|copy|import|parse`、`Thread/get`、`SearchSnippet/get` 与 `EmailSubmission/*`。IMAP 声明 `UIDPLUS` 与 RFC 6154 special-use 文件夹；POP3 声明 `UIDL`、`TOP` 与 `SASL PLAIN`。

## 应用专用密码

`POST /api/credentials` 为单个邮箱创建作用域限于 `smtp`、`imap` 与 `pop3` 的password。密钥只显示一次，并以 bcrypt 哈希存储。创建或删除凭据需要 sudo 提权；应用密码不能用于 HTTP API 或另一个邮箱。

## 垃圾邮件与发件人认证

- SPF、DKIM 与 DMARC 在 DATA 阶段校验，预算 2 秒并缓存 DNS。
- 加权垃圾邮件评分会检查认证失败、伪造、钓鱼短语、URL 不匹配、危险附件、贝叶斯 token 等。
- 邮件**不会在 SMTP 阶段被拒收**：超过阈值的邮件会进入垃圾邮件文件夹，并写入 `X-Spam`/`X-Phishing` 头。
- 对于 DMARC `p=reject` 且 SPF 与 DKIM 均未对齐的域名，无论评分多少都会进入垃圾邮件。

API 会在每封邮件上暴露判定结果：`authentication: { spf, dkim, dmarc, score, phishing, phishing_reason, symbols, warnings }`。

## 配额与保留

Postal 统计邮件正文、头、收件人与清单元数据；附件字节归 Drive 所有并单独统计。Valve 会将两者汇总到工作区存储快照中。超过共享上限后，最旧的邮件会被归档，其元数据在 30 天后永久删除。

## AI 摘要

配置 Persona 后，服务器可以为新邮件生成摘要，摘要会保存在邮件上并用作列表预览。该功能需要手动开启，并由 Persona 计费。

## 事件与通知

- `mail.created` 与 `mail.deleted` 通过 `dev.solsynth.solarwatt` 命名空间的 WebSocket 网关发布。
- 新的收件箱邮件会通过 Ring/Metoer 发送推送通知；垃圾邮件不会通知。

## 认证、端口与路由

- Bearer 令牌与 sudo 由 Stargate 校验。
- HTTP `:8080`，gRPC `:9090`，以及 SMTP/IMAP/POP3 监听端口。
- 网关会把 `/postal/...` 映射到 `/api/...`。JMAP 路由位于 `/api` 之外，如需通过 Blade 暴露，需要显式添加 `[[routes]]` 或直接访问。
