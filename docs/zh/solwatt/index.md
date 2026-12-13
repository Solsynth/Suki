---
title: SolWatt
description: Solar Network 的工作区应用
---

# SolWatt

**SolWatt** 是 Solar Network 的工作区应用。它以桌面端为主，同时支持移动端和网页，把团队需要的工具——邮件、看板、文件和加密存档——集中在一个工作区中。

## 登录

SolWatt 使用你的 Solar Network 账号登录：

1. 选择 **使用 Solar Network 继续**。
2. 桌面端和移动端会通过 `solwatt://` 回调把会话交还给应用；网页端则显示设备码，在 `id.solian.app/device` 批准即可。
3. 选择一个工作区。SolWatt 需要先选定活动工作区才会进入主界面。

## 工作区

工作区是成员、套餐和数据的边界。打开 **管理工作区** 可以创建或切换工作区。

| 角色 | 等级 | 可以做什么 |
|------|------|------------|
| 查看者 | 25 | 读取工作区内容 |
| 成员 | 50 | 使用看板、文件和邮件 |
| 管理员 | 75 | 管理成员与设置 |
| 所有者 | 100 | 管理套餐、账单与删除 |

工作区控制台会显示套餐（个人、组织、附带的 Pro）、到期时间与存储配额。所有者可以邀请账号、修改角色、移除成员、订阅 Pro/企业版，并通过生成的订单二维码付款。

## 邮件

**邮件** 标签页由 Postal（ElecPostal）提供，是一个完整的邮箱客户端：

- 邮箱包含收件箱、已发送、草稿、垃圾邮件、废纸篓和归档。
- 会话视图、附件、多选以及按文件夹标记已读。
- 一个搜索与筛选栏可以搜索所有邮箱和文件夹。
- 长邮件支持 **AI 摘要**，可在邮件设置中按账号开启。
- 服务器判定为可疑时显示 **疑似钓鱼** 横幅。
- 支持别名、转发、屏蔽发件人和自定义域名。
- 可以导入 `.eml` 与 `.mbox` 归档。

## 看板

**看板** 标签页由 Ideask 提供。看板包含分组（泳道）与一个 **未分组** 泳道；任务支持描述、优先级、截止时间、完成状态、负责人、标签与附件，评论挂在任务上。

::: info 后端正在迁移
Ideask 已围绕文件夹、页面与集合重建，GitHub App 同步也在服务端停用。SolWatt 的看板界面仍指向旧的看板 API，正在迁移到新模型。当前 API 请参阅 [Ideask](ideask.md)。
:::

## 文件

**文件** 标签页是工作区网盘（DysonFS）：

- 区分已索引的文件夹与未索引的 **资源**，支持上传、新建文件夹和搜索。
- 显示工作区的用量概览与配额条。
- 应用内查看图片、视频、音频、文本与 Markdown；文本文件可以直接编辑。
- 重命名/移动/删除权限遵循文件的 ACL。

## Flywheel

**Flywheel** 保存工作区应用（例如 MaidKit）产生的端到端加密存档。工作区标签页会列出存档与审计事件，所有者可以删除 blob 并查看修订元数据。

## 通知与更新

- 通知通过 Ring 以 `dev.solsynth.solarwatt` 租户投递，推送使用 Metoer（APNs/FCM）。
- WebSocket 使用同一租户命名空间，因此任务和邮件会实时更新。
- 更新通过 Solsynth Express 分发；**设置 → 更新检查** 可以选择通道并手动检查。

## 平台

Windows、Linux 与 Android 版本通过 Express 发布。iOS 与 macOS 使用 Xcode Cloud 构建归档，网页端也有构建。界面以桌面端为主，在小屏幕上会切换为底部栏与抽屉布局。

## 后端服务

SolWatt 是客户端，其后端是 **LightBeam**——一组 Go 服务组成的单体仓库。它们与 LightHouse 采用相同的平台架构：每个域一个进程和一个数据库、编译期模块注册表，以及基于 Stargate 的认证。

| 服务 | 产品 | 负责内容 | 端口 |
|------|------|----------|------|
| **Valve** | 工作区 | 工作区、成员、角色、套餐、配额 | `5201` / `7201` |
| **Ideask** | 看板 | 文件夹、页面、集合、任务、评论、提醒 | `5246` / `7246` |
| **Flywheel** | 云同步 | 端到端加密 blob 修订、保留策略、审计 | `5252` / `7252` |
| **Persona** | AI | 智能体、会话、运行、SSE、记忆、网页搜索、计费 | `8090` / `9095` |
| **Express** | 分发 | 商品、通道、发布、产物、评论、开发者门户 | `8080` / `9090` |
| **ElecPostal** | Postal | 邮箱、JMAP/IMAP/POP3/SMTP、垃圾邮件、域名、配额 | `8080` / `9090`，以及邮件端口 |

客户端通过 Blade 以服务名访问：

```
https://api.solian.app/valve/...
https://api.solian.app/ideask/...
https://api.solian.app/flywheel/...
https://api.solian.app/persona/...
https://api.solian.app/postal/...
```

Express 直接通过其分发主机访问（默认 `https://dx.solsynth.dev/api`）。

## 服务页面

- [Valve](valve.md) —— 工作区、成员与套餐
- [Ideask](ideask.md) —— 文件夹、页面、集合与任务
- [Flywheel](flywheel.md) —— 加密云存档
- [Postal](postal.md) —— 邮件服务（ElecPostal）
- [Persona](persona.md) —— 智能体运行时与 AI API
- [Express](express.md) —— 应用分发与市场

这六个服务的接口也已收录到 [API 调试台](../solar-network/apis/playground.md)，并带有生成的请求与响应 schema。
