---
title: Valve
description: Workspaces, members, roles and quotas
outline: false
---

# Valve

**Valve** is the workspace authority behind SolWatt. It owns workspaces, memberships, roles and per-user permissions, plans, the quota catalog and storage accounting.

Gateway prefix: `https://api.solian.app/valve`

## Workspaces and members

Workspaces are either individual (`0`) or organization (`1`). Each account has an individual workspace; organization workspaces are shared.

| Role | Level | Default capabilities |
|------|-------|----------------------|
| Viewer | 25 | Read workspace content |
| Member | 50 | Use boards, Drive and mail |
| Admin | 75 | Manage members and projects |
| Owner | 100 | Manage plan, billing and deletion |

Permission flags include `can_manage_workspace`, `can_manage_members`, `can_manage_billing`, `can_create_projects`, `can_manage_projects`, `can_use_ideask` and `can_use_drive`. Permission resolution follows this order: per-account override → role template → built-in role defaults.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/workspaces` | List workspaces |
| `GET` | `/workspaces/individual` | Your personal workspace |
| `POST` | `/workspaces` | Create a workspace |
| `GET`/`PATCH`/`DELETE` | `/workspaces/:slug` | Workspace detail and settings |
| `GET` | `/workspaces/:slug/members` | Members |
| `POST` | `/workspaces/:slug/members/invite` | Invite |
| `PATCH`/`DELETE` | `/workspaces/:slug/members/:accountId` | Change role or remove |
| `GET`/`POST`/`PATCH`/`DELETE` | `/workspaces/:slug/groups` | Account groups |

## Plans and quotas

| Plan | Projects | Members | Tasks/project | Storage | Daemons |
|------|---------:|--------:|--------------:|--------:|--------:|
| Free | 3 | 5 | 100 | 1 GiB | 3 |
| Pro | 20 | 50 | 1000 | 10 GiB | 5 |
| Enterprise | 100 | 500 | 10000 | 100 GiB | 25 |

Plan presets are seeded into the database and mirrored to the wallet catalog. Add-ons grant extra projects, members, storage or daemons for 30 days. Account storage quota combines leveling, perks and purchased extra quota; workspace quota is the plan preset plus active add-ons.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/workspaces/:slug/plan/status` | Current plan and expiry |
| `POST` | `/workspaces/:slug/plan/subscribe` | Subscribe |
| `POST` | `/workspaces/:slug/plan/assign-bundled` / `unassign-bundled` | Bundled Pro |
| `GET` | `/workspaces/:slug/quota` | Workspace quota |
| `GET` | `/workspaces/:slug/quota/storage` | Storage usage |
| `GET` | `/workspaces/:slug/quota/check` | Check a resource |
| `GET` | `/workspaces/:slug/quota/catalog` | Quota catalog |
| `POST` | `/workspaces/:slug/quota/addons/:identifier/order` | Buy an add-on |
| `GET`/`POST` | `/billing/quota`, `/billing/quota/purchase` | Account storage quota |

## Permissions

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/workspaces/:slug/permissions/check` | Check a permission |
| `GET` | `/workspaces/:slug/permissions/roles` | Role templates |
| `GET`/`PUT` | `/workspaces/:slug/permissions/roles/:roleLevel` | Edit a role template |
| `GET`/`PUT` | `/workspaces/:slug/permissions/users/:accountId` | Per-user overrides |

## gRPC and events

Valve serves `DyWorkspaceService` (workspace lookup, membership, permissions, plan quota, member accounts) and `DyQuotaService.GetUsedQuota`. It consumes NATS payment events to activate plans and add-ons, and runs a plan-expiry job hourly at `:15`.
