---
title: LightBeam
description: Solar Network 工作区背后的创作与分发服务
---

**LightBeam** 是 Solar Network 创作与分发技术栈的 Go 单体仓库。它承载 SolWatt 用于工作区、看板、文件、邮件、AI 与应用分发的各项服务。与 LightHouse 一样，它使用共享的 Go 平台、每个服务独立的编译期模块注册表，以及每个域一个进程和一个数据库。

## 服务

| 服务 | 产品 | 负责内容 | 端口 |
|------|------|----------|------|
| **Valve** | 工作区 | 工作区、成员、角色、按用户权限、套餐、配额 | `5201` / `7201` |
| **Ideask** | 看板 | 文件夹、页面、集合、任务、指派、评论、提醒 | `5246` / `7246` |
| **Flywheel** | 云同步 | 端到端加密、按包划分的 blob 修订、保留策略、审计 | `5252` / `7252` |
| **Persona** | AI | 智能体定义、会话、运行、SSE 流式输出、记忆、网页搜索、计费 | `8090` / `9095` |
| **Express** | 分发 | 市场商品、通道、发布、产物、开发者门户、`express` CLI | `8080` / `9090` |
| **ElecPostal** | Postal | 邮箱、JMAP/IMAP/POP3/SMTP、垃圾邮件与发件人认证、自定义域名、配额 | `8080` / `9090`，以及邮件端口 |

Valve、Ideask、Flywheel 与 Persona 提供 `/health`、`/alive`、`/healthz` 与 `/api/modules`。Express 与 ElecPostal 保留各自的上游接口：Express 为 `/health` 与 `/api/modules`，ElecPostal 为 `/health` 与 `/jmap/session`。除非另行配置，ElecPostal 还会绑定 SMTP `25`/`587`/`465`、IMAP `143` 与 POP3 `110`。

## 路由

客户端通过 Blade 以服务名访问：

```
https://api.solian.app/valve/...
https://api.solian.app/ideask/...
https://api.solian.app/flywheel/...
https://api.solian.app/persona/...
https://api.solian.app/postal/...
```

Express 直接通过其分发主机访问（默认 `https://dx.solsynth.dev/api`），不经过 Solar Network 网关。

## 页面

- [Persona](persona.md) —— 智能体运行时与 AI API
- [Postal](postal.md) —— 邮件服务（ElecPostal）
- [Valve](valve.md) —— 工作区、成员与套餐
- [Ideask](ideask.md) —— 看板与任务
- [Flywheel](flywheel.md) —— 加密云存档
- [Express](express.md) —— 应用分发与市场

## 客户端

- [SolWatt](../solwatt/index.md) —— 工作区应用
- [GroovyBox](../groovybox/index.md) —— 音乐播放器，使用 Pulsar 而非 LightBeam
- [Termian](../termian/index.md) —— 终端客户端，使用 Postal 处理邮件
