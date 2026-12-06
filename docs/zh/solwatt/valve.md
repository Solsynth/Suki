---
title: Valve
description: 工作区、成员、角色与配额
outline: false
---

# Valve

**Valve** 是 SolWatt 背后的工作区权限服务，负责工作区、成员关系、角色与用户级权限，以及套餐、配额目录与存储核算。

网关前缀：`https://api.solian.app/valve`

## 工作区与成员

工作区分为个人（`0`）与组织（`1`）。每个账号都有一个个人工作区；组织工作区由成员共享。

| 角色 | 等级 | 默认能力 |
|------|------|----------|
| 查看者 | 25 | 读取工作区内容 |
| 成员 | 50 | 使用看板、网盘与邮件 |
| 管理员 | 75 | 管理成员与项目 |
| 所有者 | 100 | 管理套餐、账单与删除 |

权限标志包括 `can_manage_workspace`、`can_manage_members`、`can_manage_billing`、`can_create_projects`、`can_manage_projects`、`can_use_ideask`、`can_use_drive`。权限解析顺序为：账号级覆盖 → 角色模板 → 内置角色默认值。

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/workspaces` | 列出工作区 |
| `GET` | `/workspaces/individual` | 个人工作区 |
| `POST` | `/workspaces` | 创建工作区 |
| `GET`/`PATCH`/`DELETE` | `/workspaces/:slug` | 工作区详情与设置 |
| `GET` | `/workspaces/:slug/members` | 成员 |
| `POST` | `/workspaces/:slug/members/invite` | 邀请 |
| `PATCH`/`DELETE` | `/workspaces/:slug/members/:accountId` | 修改角色或移除 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/workspaces/:slug/groups` | 账号分组 |

## 套餐与配额

| 套餐 | 项目 | 成员 | 每项目任务 | 存储 | 守护进程 |
|------|-----:|-----:|-----------:|-----:|---------:|
| 免费 | 3 | 5 | 100 | 1 GiB | 3 |
| Pro | 20 | 50 | 1000 | 10 GiB | 5 |
| 企业 | 100 | 500 | 10000 | 100 GiB | 25 |

套餐预设会写入数据库并尽力同步到钱包目录。附加项可以额外提供项目、成员、存储或守护进程，有效期 30 天。账号存储配额由等级、特权与购买额度组成；工作区配额由套餐预设与生效的附加项组成。

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/workspaces/:slug/plan/status` | 当前套餐与到期时间 |
| `POST` | `/workspaces/:slug/plan/subscribe` | 订阅 |
| `POST` | `/workspaces/:slug/plan/assign-bundled` / `unassign-bundled` | 附带的 Pro |
| `GET` | `/workspaces/:slug/quota` | 工作区配额 |
| `GET` | `/workspaces/:slug/quota/storage` | 存储用量 |
| `GET` | `/workspaces/:slug/quota/check` | 检查某项资源 |
| `GET` | `/workspaces/:slug/quota/catalog` | 配额目录 |
| `POST` | `/workspaces/:slug/quota/addons/:identifier/order` | 购买附加项 |
| `GET`/`POST` | `/billing/quota`、`/billing/quota/purchase` | 账号存储配额 |

## 权限

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/workspaces/:slug/permissions/check` | 检查权限 |
| `GET` | `/workspaces/:slug/permissions/roles` | 角色模板 |
| `GET`/`PUT` | `/workspaces/:slug/permissions/roles/:roleLevel` | 编辑角色模板 |
| `GET`/`PUT` | `/workspaces/:slug/permissions/users/:accountId` | 账号级覆盖 |

## gRPC 与事件

Valve 提供 `DyWorkspaceService`（工作区查询、成员关系、权限、套餐配额、成员账号）与 `DyQuotaService.GetUsedQuota`。它消费 NATS 支付事件来激活套餐与附加项，并每小时的第 15 分钟运行套餐过期任务。
