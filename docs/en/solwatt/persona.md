---
title: Persona
description: The agent runtime behind Thoughts and AI features
outline: false
---

# Persona

**Persona** is Solar Network's agent runtime. It serves the **Thoughts** assistant in Solian, [Snya](../snya/index.md) companion conversations, mail summaries in SolWatt, and any other service that needs a model call. Agents are defined in TOML on the server; clients pick an agent and converse with it.

Gateway prefix: `https://api.solian.app/persona`

## Agent definitions

Each agent is a TOML entry with an ID, name, system prompt, model reference (`provider/model`), sampling defaults, abilities and optional billing multiplier:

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

Providers and their models live in separate TOML files and carry pricing per **one million** input/output tokens. A model without a `pricing` block is free.

## Abilities

| Ability | Effect |
|---------|--------|
| `chat` | Solar Network chat tools; requires integration credentials |
| `solar_network` | Look up accounts, posts, profiles and messages |
| `memory` / `saved_memory` / `cross_conversation_memory` | Long-term memory and recall |
| `mood` / `relationship` | Track the agent's mood and relationship summary |
| `humanizer` | Natural writing style overlay |
| `web_search` | Web search tool; requires search to be enabled |
| `tasks` | Create, list, update and delete tasks |
| `autonomous` / `surfing` | Scheduled autonomous runs and feed surfing |

Server skills are loaded dynamically: `chat`, `solar_network`, `memory`, `tasks` and `web_search`. Caller-owned tools are namespaced with `local_`.

## REST API

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/agents` | List available agents |
| `GET` | `/agents/:id` | Agent detail |
| `GET` | `/models` | Models, providers and pricing |
| `POST` | `/conversations` | Create a conversation |
| `GET` | `/conversations` | List conversations |
| `GET`/`DELETE` | `/conversations/:id` | Read or delete a conversation |
| `GET`/`POST` | `/conversations/:id/messages` | Message history and send |
| `POST` | `/conversations/:id/runs` | Start a run (`stream: true` for SSE) |
| `GET` | `/conversations/:id/runs` | Run history |
| `POST` | `/conversations/:id/runs/:runId/tool-results` | Resume a run that called a client tool |
| `POST` | `/conversations/:id/compact` | Compact a long conversation |
| `GET`/`POST`/`PATCH`/`DELETE` | `/conversation-groups` | Conversation folders |
| `POST` | `/responses` | Native stateful response contract |

### Streaming

`POST /conversations/:id/runs` with `stream: true` returns Server-Sent Events:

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

A run pauses when the model calls a client-owned tool and resumes through the `tool-results` endpoint within two minutes.

### OpenAI-compatible API

```
POST /v1/chat/completions
POST /api/v1/chat/completions
```

This stateless surface accepts `agent_id`, `model`, `messages`, `tools`, `server_tools`, `stream` and `overrides`. It does not persist conversations or runs. It accepts a normal bearer token or a scoped `sat_...` AI credential.

### Memories and search

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/memories` | List or create memories |
| `DELETE` | `/memories/:id` | Delete a memory |
| `DELETE` | `/agents/:id/memories` | Clear an agent's memories |
| `POST` | `/web/search` | Web search |
| `GET` | `/web/search/engines` | Available engines |
| `GET`/`PUT` | `/web/search/preference` | Per-account engine preference |

Memories are scoped to `user` (account-wide) or `agent` (shared across accounts). Pinned memories survive message scrolling and are injected outside the long-term budget.

## Billing

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/billing/me` | Limits, spending quota, blacklist status and usage |
| `PUT` | `/billing/me/spending-quota` | Set the instant-charge threshold |
| `POST` | `/billing/me/settle` | Settle unpaid usage now |
| `GET` | `/billing/me/ledger` | Usage ledger |
| `GET` | `/billing/me/ledger/summary` | Ledger summary |
| `GET`/`POST`/`DELETE` | `/openai/credentials` | Scoped AI credentials |

Usage is priced per model, multiplied by the agent's `billingMultiplier` and the configured service fee. Runs are authorized against hourly/daily limits; settlement runs daily at 00:00 UTC, and a failed wallet charge blacklists the account until an admin clears it.

## Internal surface

Persona also serves `DyPersonalityService` (agents, runs, completions) and `DyEmbeddingService` (embeddings) over gRPC on `:9095`. The gRPC surface is for other LightBeam/LightHouse services and carries no billing parameters.

## Auth and ports

- Inbound bearer tokens are validated by Stargate over gRPC.
- HTTP `:8090`, gRPC `:9095`.
- Persona has no websocket server; it uses SSE and an outbound websocket client for Solar Network chat integration.
