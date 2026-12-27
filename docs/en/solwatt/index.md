---
title: SolWatt
description: The Solar Network workspaces app
---

# SolWatt

**SolWatt** is the workspace app for Solar Network. It is built for desktop but runs on mobile and the web, and it groups the tools a team needs — mail, Ideask pages and tasks, Drive files and encrypted saves — under one workspace.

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
| Member | 50 | Work with Ideask, Drive and mail |
| Admin | 75 | Manage members and settings |
| Owner | 100 | Manage plans, billing and deletion |

The workspace console shows the plan (personal, organization, bundled Pro), expiry and storage quota. Owners can invite accounts, change roles, remove members, subscribe to Pro/Enterprise and pay through the generated order QR.

## Mail

The **Mail** lens is a full mailbox client backed by Postal (ElecPostal):

- Mailboxes with Inbox, Sent, Drafts, Spam, Trash and Archive. Trash can be emptied, and deleting a mailbox removes its emails, aliases and forwarding rules after confirmation.
- Conversation threads, attachments and per-folder mark-as-read. Selection can extend across pages with **Select all N**; messages can be starred, moved, trashed or permanently deleted.
- A single search and filter bar searches every mailbox and folder.
- Attachments live in Drive and open through the file detail view or the in-app preview.
- **AI summaries** for long messages, enabled per account in mail settings.
- A **Likely phishing** banner when the server flags a message.
- Settings for aliases, forwarding, blocked senders and custom domains.
- Import of `.eml` and `.mbox` archives.

## Ideask

The **Ideask** lens is one tree over folders, pages, collections and tasks, backed by Ideask:

- **Folders and pages** nest in a workspace tree. The sidebar lists **Favorites** shared across mail conversations, folders, pages and Drive files, then the active section's own tree.
- **Pages** open in the workspace tab strip and use a block editor over a Markdown body. Icon, cover, tags and properties stay in a frontmatter block outside the editor and are saved back verbatim.
- **Collections** are typed tables over pages with text, number, date, select, multi-select, checkbox, URL, person and relation properties, plus table, board, calendar and list views.
- **Tasks** carry descriptions, priority, deadline, completion state, assignees, tags, attachments, comments and a task key. They can be filtered and shown as lists or boards, and a server cron fires reminders at 24h, 12h, 6h, 3h, 1h, 30m, 15m and 5m before the deadline.

The older board-centric API and its GitHub App issue sync are retired. See [Ideask](ideask.md) for the service model and API.

## Drive

The **Drive** lens is the workspace Drive (DysonFS):

- Separate indexed folders and unindexed **Assets**, upload, new folder and search. A pane switch moves between cloud and local browsing, and the usage overview and quota bar for the workspace dock at the bottom of the sidebar.
- The file detail view edits file metadata and per-file access management. Rename, move and delete permissions follow the file's ACL.
- The in-app viewer handles images, video, audio, text, Markdown and document previews; text files can be edited in place. On desktop, file details and previews can open in their own window.
- Drive bookmarks join the shared **Favorites** list in the sidebar.

## Flywheel

**Flywheel** stores end-to-end encrypted saves produced by workspace apps (for example MaidKit). The workspace tab lists saves and audit events, and owners can delete blobs and review revision metadata.

## Workspace shell and settings

The main rail has five lenses: **Mail**, **Ideask**, **Drive**, **Profile** and **Settings**. Opened pages, mail and Drive documents collect in a tab strip in the title bar, and the active page stays in place while you move through Ideask folders and collections.

Settings → **App settings** covers:

- **Language** — follow the system, English or Simplified Chinese.
- **Appearance** — system, light or dark theme, eight accent presets plus a custom color picker, and alternate app icons on iOS and macOS.
- **Push notifications** — register this device, inspect registration status and remove existing SolWatt push subscriptions for the account.
- **Update Checks** — choose the Solsynth Express release channel and check manually.

Notifications arrive through Ring under the `dev.solsynth.solarwatt` tenant, with push delivery over Metoer (APNs/FCM). The websocket connection uses the same tenant namespace, so tasks and mail update live. Updates are distributed through Solsynth Express.

## Platforms

Windows, Linux and Android builds are published through Express. iOS and macOS are archived with Xcode Cloud, and there is a web build. The interface is desktop-first, with a rail on wide screens and a bottom bar and drawer on small screens. On Windows, Linux and macOS, file details and media previews can open in separate native windows so you can keep them beside the workspace.

## Backend services

SolWatt is the client; its backend is **LightBeam**, a Go monorepo of services. The services share the LightHouse platform architecture: one process and database per domain, a compile-time module registry, and Stargate-based authentication.

| Service | Product | Owns | Ports |
|---------|---------|------|-------|
| **Valve** | Workspaces | Workspaces, members, roles, plans, quotas | `5201` / `7201` |
| **Ideask** | Ideask | Folders, pages, collections, tasks, comments, reminders | `5246` / `7246` |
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
