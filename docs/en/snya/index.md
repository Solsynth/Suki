---
title: Snya
description: Solar Network companion app for Personality Core agents
---

# Snya

**Snya** is the Solar Network companion app from Solsynth, formerly called Persynth. It runs on macOS, Windows, Linux, iOS, Android and the web, and connects your Solar Network account to Personality Core agents: streaming conversations, durable background runs, memories, knowledge bases, images and files, and tools from plugins and MCP servers.

Snya passes your refreshed Solar Network access token to Personality Core; it does not ask for a separate Personality Core token. For the agent runtime and its REST API, see [Persona](../solwatt/persona.md).

## Signing in

Snya opens on a sign-in gate and the chat is only reachable after signing in with Solar Network. The same panel handles the approval a web sign-in has to show.

| Platform | Sign-in flow |
|----------|--------------|
| Android, iOS, macOS | OAuth with PKCE, callback `snya://oauth/callback` |
| Windows, Linux | OAuth with PKCE, loopback callback `http://127.0.0.1:42872/oauth/callback` |
| Web | OAuth device flow at `id.solian.app/auth/device` |

Register those callback URLs on the Solar Network OAuth client for every target that uses them. The web build needs no callback because it polls the device flow until the account approves it.

If you use a different OAuth client, set it at build time:

```sh
flutter run --dart-define=SOLAR_OAUTH_CLIENT_ID=persona
```

If the server rejects a session mid-use, the thread and composer are replaced by the sign-in panel instead of an error over a dead input. Signing in as another account drops the previous account's agents, threads and open conversation.

## Conversations

Snya opens on the active agent's persistent **Main conversation**, laid out like an instant-message thread:

- Your messages sit in right-side bubbles; replies render directly on the thread as Markdown.
- The header is the agent's contact card: ASCII-face avatar, presence dot, name and whether the agent is online. Tap it to switch agents.
- Clock chips separate conversation periods, and a waiting indicator holds the reply slot while a run is pending.
- A new chat is a draft until its first message creates a thread.

The header's **Conversations** button opens the thread directory as a sheet, with the **Main conversation** tile at the top. A thread is one line with its title, agent and last activity. Secondary-click a row on desktop to move it into a group, take it out, or delete it; on mobile, long-press to start a selection and use the selection strip to move or delete the set. Deleting a thread removes its messages and runs.

### Groups and pinned memories

Groups are named collections owned by the account and shown as collapsible tiles in the thread directory. A group's menu renames, archives or deletes it.

What the companion learns while talking in a grouped thread is pinned in the memory store and injected into later runs outside the long-term memory budget. Filing an existing conversation under a group pins what it has already taught. Archiving a group moves it and its conversations under an **Archived** tile; unarchiving restores them. Deleting a group ungroups its conversations and releases the retention, but the learned memories stay active. Clear an agent's memories separately when you want them gone.

## Durable runs and controls

Every turn is submitted as a server-side async run and read from its event stream. If the connection drops, Snya reconnects with the last event id; stopping a turn requests cancellation.

While a run is waiting on you:

- An `ask_user` question appears as a form above the composer.
- A client tool waiting for approval appears as an Approve/Deny card.
- Unread `notify_user` notifications and their actions collect in the header's **Inbox**.

The composer also carries the model and reasoning controls:

- **Model** — choosing a model persists an override below the agent and system default and applies to the next run.
- **Reasoning effort** — pick **Low**, **Medium** or **High**; the level is remembered across launches. Tapping the active level again returns to the model's default.
- **Context readout** — shows the conversation's tokens, the peak prompt against the model's context window, and the runs in the thread. Tap it to inspect the token budget, summary checkpoint, or compact the thread now.
- **Usage** — Settings → **Usage** reads the server's metered billing ledger for 24 hours, 7 days or 30 days. Totals are separated per currency, and charges can be filtered by action, endpoint, device, address or credential. The search-engine preference sits above the breakdown: each engine is priced per call, and choosing one restricts web searches to that engine.

## Images, files and long pastes

- Picked images upload to Solar Drive on a pool of three uploads. Each image has a tile with progress; a failed upload stays on the strip so you can retry or remove it, and removing it aborts the upload. The turn waits until every file arrives. An image-only turn needs no text.
- The attach button also opens your Solar Drive: link a file already there by id, search it by name (newest images first), or paste an id directly. Linked files are not uploaded again.
- A message pasted into the composer that is at least 1,000 characters long becomes an editable text attachment before sending. It travels as a named text part the companion reads as a document; it is not uploaded to Solar Drive.
- Whether a model can read an image comes from the server's model list (`GET /persona/models`) and Personality Core's resolution of declared modalities, provider flags and known multimodal models. If the model cannot take images, Snya does not pretend otherwise.

### Image viewer

Any picture opens full screen over the conversation it came from. Pinch, scroll or double-tap to zoom; drag to pan once zoomed; swipe to the next picture in the turn; pull down to dismiss. The chrome hides after three seconds and returns on a tap. Keyboard controls: `Esc` closes, arrow keys page, `+` and `-` zoom, and `F` fits.

## Knowledge bases

Knowledge bases give agents searchable documents from two source types:

- **Solar Drive files** — add a file, or replace it with a newer Drive file. Unchanged sections keep their embeddings, and deleting a source removes its chunks while leaving the Drive file in place.
- **VitePress sites** — sync a deployed site (read from `sitemap.xml`) or a local docs folder allowed by the server's `vitepressRoots`, optionally mapping it to a public URL. Sync can be limited by path prefix and page count; changed pages become new versions and unchanged pages are skipped.

Choose an embedding model when creating the base; it is fixed after creation. The server default is a 1536-dimension model. Search combines full-text and embedding results, and every hit cites its source and heading path. If vector search is unavailable, the base falls back to full-text matches and says so.

## Account console

Settings covers the account-side controls:

| Section | What it manages |
|---------|-----------------|
| Catalog | Create, edit and delete user-owned agents, including default and always-on knowledge bases |
| Providers | Add OpenAI-compatible providers with base URL, model list (or auto-discovery from `/models`), context window, completion limit and vision support |
| Credentials | Provider keys and scoped credentials |
| Connections | [MCP servers and script plugins](plugins.md) |
| Knowledge | Knowledge bases and their sources |
| Devices | Approve an `agentd login` code, list online nodes and choose a preferred node |
| Usage | Metered billing ledger and web search engine preference |
| General | Notification delivery preferences |

## Platforms

Snya uses Material 3 with a desktop window frame. Conversation, attachments, image viewing, knowledge bases and account settings are available on all targets. Script plugins and MCP connections are desktop and mobile features; the web build does not offer them.

## Related

- [Plugins and MCP](plugins.md) — script plugins, MCP servers and on-demand tools
- [Persona](../solwatt/persona.md) — the agent runtime behind Personality Core
- [Solar Network](../solar-network/index.md) — accounts, drives and the rest of the platform
