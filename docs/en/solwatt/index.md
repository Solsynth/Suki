---
title: SolWatt
description: The Solar Network workspaces app
---

# SolWatt

**SolWatt** is the workspace app for Solar Network. It is built for desktop but runs on mobile and the web, and it groups the tools a team needs — mail, boards, files and encrypted saves — under one workspace.

## Signing in

SolWatt uses your Solar Network account to sign you in:

1. Choose **Continue with Solar Network**.
2. On desktop and mobile the browser hands the session back through the `solwatt://` callback; on the web a device code is shown instead — approve it at `id.solian.app/device`.
3. Pick a workspace. SolWatt requires an active workspace before the shell opens.

## Workspaces

A workspace is the boundary for members, plans and data. Open **Manage workspaces** to create or switch between them.

| Role | Level | Can do |
|------|-------|--------|
| Viewer | 25 | Read workspace content |
| Member | 50 | Work with boards, files and mail |
| Admin | 75 | Manage members and settings |
| Owner | 100 | Manage plans, billing and deletion |

The workspace console shows the plan (personal, organization, bundled Pro), expiry and storage quota. Owners can invite accounts, change roles, remove members, subscribe to Pro/Enterprise and pay through the generated order QR.

## Mail

The **Mail** tab is a full mailbox client backed by Postal (ElecPostal):

- Mailboxes with Inbox, Sent, Drafts, Spam, Trash and Archive.
- Conversation threads, attachments, multi-select and per-folder mark-as-read.
- A single search and filter bar that searches every mailbox and folder.
- **AI summaries** for long messages, enabled per account in mail settings.
- A **Likely phishing** banner when the server flags a message.
- Settings for aliases, forwarding, blocked senders and custom domains.
- Import of `.eml` and `.mbox` archives.

## Boards

The **Boards** tab is powered by Ideask. Boards contain groups (lanes) and an **Ungrouped** lane; tasks have descriptions, priority, deadline, completion, assignees, tags and attachments, and comments live on the task.

::: info Backend in transition
Ideask was rebuilt around folders, pages and collections, and the GitHub App sync was retired server-side. The board UI in SolWatt still targets the older board API and is being migrated to the new model. See [Ideask](ideask.md) for the current API.
:::

## Files

The **Files** tab is the workspace Drive (DysonFS):

- Separate indexed folders and unindexed **Assets**, upload, new folder and search.
- A usage overview and quota bar for the workspace.
- In-app viewer for images, video, audio, text and Markdown; text files can be edited in place.
- Rename/move/delete permissions follow the file's ACL.

## Flywheel

**Flywheel** stores end-to-end encrypted saves produced by workspace apps (for example MaidKit). The workspace tab lists saves and audit events, and owners can delete blobs and review revision metadata.

## Notifications and updates

- Notifications arrive through Ring under the `dev.solsynth.solarwatt` tenant; push uses Metoer (APNs/FCM).
- The websocket connection uses the same tenant namespace, so tasks and mail update live.
- Updates are distributed through Solsynth Express; **Settings → Update Checks** lets you choose the channel and check manually.

## Platforms

Windows, Linux and Android builds are published through Express. iOS and macOS are archived with Xcode Cloud, and there is a web build. The interface is desktop-first but adapts to a bottom bar and drawer on small screens.

## Backend services

SolWatt is the client; its backend is **LightBeam**, a Go monorepo of services. The services share the LightHouse platform architecture: one process and database per domain, a compile-time module registry, and Stargate-based authentication.

| Service | Product | Owns | Ports |
|---------|---------|------|-------|
| **Valve** | Workspaces | Workspaces, members, roles, plans, quotas | `5201` / `7201` |
| **Ideask** | Boards | Folders, pages, collections, tasks, comments, reminders | `5246` / `7246` |
| **Flywheel** | Cloud sync | End-to-end encrypted blob revisions, retention, audit | `5252` / `7252` |
| **Persona** | AI | Agents, conversations, runs, SSE, memories, web search, billing | `8090` / `9095` |
| **Express** | Distribution | Products, channels, releases, artifacts, reviews, developer portal | `8080` / `9090` |
| **ElecPostal** | Postal | Mailboxes, JMAP/IMAP/POP3/SMTP, spam, domains, quota | `8080` / `9090`, plus mail ports |

Clients reach the services through Blade by service name:

```
https://api.solian.app/valve/...
https://api.solian.app/ideask/...
https://api.solian.app/flywheel/...
https://api.solian.app/persona/...
https://api.solian.app/postal/...
```

Express is reached directly at its distribution host (`https://dx.solsynth.dev/api` by default).

## Service pages

- [Valve](valve.md) — workspaces, members and plans
- [Ideask](ideask.md) — folders, pages, collections and tasks
- [Flywheel](flywheel.md) — encrypted cloud saves
- [Postal](postal.md) — mail service (ElecPostal)
- [Persona](persona.md) — agent runtime and AI API
- [Express](express.md) — app distribution and marketplace

The endpoints from all six services are also indexed in the [API Playground](../solar-network/apis/playground.md) with generated request and response schemas.
