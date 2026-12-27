---
title: Persona
description: 支撑寻思与 AI 功能的智能体运行时
outline: false
---

# Persona

**Persona** 是 Solar Network 的智能体运行时。它为 Solian 中的**寻思**助手、[Snya](../snya/index.md) 的伙伴对话、SolWatt 的邮件摘要，以及任何需要调用模型的服务提供支持。智能体在服务端通过 TOML 定义，客户端选择智能体并与之对话。

网关前缀：`https://api.solian.app/persona`

## 智能体定义

每个智能体是一条 TOML 配置，包含 ID、名称、系统提示词、模型引用（`provider/model`）、采样参数、能力与可选的计费倍率：

```toml
[[agents.items]]
id = "mochi"
name = "Mochi"
systemPromptFile = "prompts/mochi.md"
model = "openai/gpt-4.1-mini"
temperature = 0.7
maxCompletionTokens = 4096
abilities = ["memory", "mood", "relationship", "web_search"]
enabled = true
```

提供方及其模型位于单独的 TOML 文件中，价格按**每百万**输入/输出 token 计。没有 `pricing` 段的模型是免费的。

## 能力

| 能力 | 作用 |
|------|------|
| `chat` | Solar Network 聊天工具；需要集成凭据 |
| `solar_network` | 查询账号、帖子、资料与消息 |
| `memory` / `saved_memory` / `cross_conversation_memory` | 长期记忆与回忆 |
| `mood` / `relationship` | 记录智能体的心情与关系摘要 |
| `humanizer` | 自然写作风格层 |
| `web_search` | 网页搜索工具；需要开启搜索 |
| `tasks` | 创建、列出、更新与删除任务 |
| `autonomous` / `surfing` | 定时自主运行与信息流冲浪 |

服务端技能会动态加载：`chat`、`solar_network`、`memory`、`tasks`、`web_search`。调用方自带的工具使用 `local_` 前缀。

## REST API

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/agents` | 列出可用智能体 |
| `GET` | `/agents/:id` | 智能体详情 |
| `GET` | `/models` | 模型、提供方与价格 |
| `POST` | `/conversations` | 创建会话 |
| `GET` | `/conversations` | 列出会话 |
| `GET`/`DELETE` | `/conversations/:id` | 读取或删除会话 |
| `GET`/`POST` | `/conversations/:id/messages` | 消息历史与发送 |
| `POST` | `/conversations/:id/runs` | 开始运行（`stream: true` 使用 SSE） |
| `GET` | `/conversations/:id/runs` | 运行历史 |
| `POST` | `/conversations/:id/runs/:runId/tool-results` | 恢复调用了客户端工具的运行 |
| `POST` | `/conversations/:id/compact` | 压缩长会话 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/conversation-groups` | 会话分组 |
| `POST` | `/responses` | 原生有状态响应契约 |

### 流式输出

`POST /conversations/:id/runs` 携带 `stream: true` 时返回 Server-Sent Events：

```
run.started
message.delta
tool_call.delta
reasoning.delta
tool_call.completed
tool_call.client
message.completed
run.completed
run.failed
heartbeat
```

当模型调用客户端工具时运行会暂停，并在两分钟内通过 `tool-results` 接口恢复。

### OpenAI 兼容接口

```
POST /v1/chat/completions
POST /api/v1/chat/completions
```

这是无状态接口，接受 `agent_id`、`model`、`messages`、`tools`、`server_tools`、`stream` 与 `overrides`，不会写入会话或运行记录。它可以使用普通 Bearer 令牌或作用域受限的 `sat_...` AI 凭据。

### 记忆与搜索

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/memories` | 列出或创建记忆 |
| `DELETE` | `/memories/:id` | 删除记忆 |
| `DELETE` | `/agents/:id/memories` | 清空智能体记忆 |
| `POST` | `/web/search` | 网页搜索 |
| `GET` | `/web/search/engines` | 可用搜索引擎 |
| `GET`/`PUT` | `/web/search/preference` | 按账号的搜索引擎偏好 |

记忆作用域分为 `user`（账号级）与 `agent`（跨账号共享）。置顶记忆不会随消息滚动而丢失，并且不计入长期记忆预算。

## 计费

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/billing/me` | 限额、消费额度、黑名单状态与用量 |
| `PUT` | `/billing/me/spending-quota` | 设置即时扣费阈值 |
| `POST` | `/billing/me/settle` | 立即结算未支付用量 |
| `GET` | `/billing/me/ledger` | 用量账本 |
| `GET` | `/billing/me/ledger/summary` | 账本摘要 |
| `GET`/`POST`/`DELETE` | `/openai/credentials` | 作用域受限的 AI 凭据 |

用量按模型计价，并乘以智能体的 `billingMultiplier` 与配置的服务费。运行会根据小时/日限额授权；结算在 UTC 00:00 每日执行，钱包扣款失败会将账号加入黑名单，直到管理员解除。

## 内部接口

Persona 还在 `:9095` 上通过 gRPC 提供 `DyPersonalityService`（智能体、运行、补全）与 `DyEmbeddingService`（向量）。gRPC 接口供其他 LightBeam/LightHouse 服务使用，不携带计费参数。

## 认证与端口

- 入站 Bearer 令牌由 Stargate 通过 gRPC 校验。
- HTTP `:8090`，gRPC `:9095`。
- Persona 没有 WebSocket 服务端；它使用 SSE，并通过出站 WebSocket 客户端接入 Solar Network 聊天。
