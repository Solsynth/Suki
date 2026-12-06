---
title: Ideask
description: 工作区的文件夹、页面、集合与任务
outline: false
---

# Ideask

**Ideask** 是工作区的知识与任务服务。当前后端围绕**文件夹、页面与集合**（类似 Notion）组织，同时提供任务、负责人、评论与提醒。

网关前缀：`https://api.solian.app/ideask`

::: warning 近期重构
Ideask 已围绕文件夹、页面与集合重建。旧的以看板为中心的 API 与 GitHub App issue 同步在当前后端中已停用；部分客户端仍显示旧的看板界面，正在跟进。历史权限键仍保留 `boards.*` 名称。
:::

## 文件夹与页面

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/folders` | 列出或创建文件夹（通过 `parent_id` 嵌套） |
| `GET`/`PATCH`/`DELETE` | `/folders/:id` | 文件夹详情 |
| `POST` | `/folders/:id/move` | 移动文件夹 |
| `GET` | `/folders/:id/contents` | 文件夹内容 |
| `GET`/`POST` | `/pages` | 列出或创建页面 |
| `GET`/`PATCH`/`DELETE` | `/pages/:id` | 页面详情 |
| `POST` | `/pages/:id/move` | 移动页面 |
| `GET`/`PUT` | `/pages/:id/body` | Markdown 正文 |
| `GET` | `/pages/:id/blocks`、`/backlinks`、`/children` | 页面结构 |
| `GET` | `/workspaces/:id/tree` | 完整工作区树 |
| `GET` | `/workspaces/:id/search` | 全文搜索 |

页面支持可见性（私有/工作区）、图标、封面、标签、属性与排序。正文以 Markdown 存储，并维护全文检索向量。

## 集合

集合是建立在页面之上的类型化表格，属性结构不可变，并带有保存的视图。

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/collections` | 列出或创建 |
| `GET`/`PATCH`/`DELETE` | `/collections/:id` | 集合详情 |
| `POST`/`PATCH`/`DELETE` | `/collections/:id/properties[/:propId]` | 属性结构 |
| `POST` | `/collections/:id/rows` | 添加行 |
| `POST` | `/collections/:id/rows/:pageId/move` | 调整行顺序 |
| `GET`/`POST`/`PATCH`/`DELETE` | `/collections/:id/views[/:viewId]` | 保存的视图 |
| `POST` | `/collections/:id/query` | 查询行 |
| `POST` | `/collections/:id/views/:viewId/query` | 通过视图查询 |
| `POST` | `/collections/:id/indexes` | 创建索引 |

属性类型：`text`、`number`、`date`、`select`、`multi_select`、`checkbox`、`url`、`person`、`relation`。视图类型：表格、看板、日历、列表。查询过滤支持 `and`/`or`、排序、分组、搜索与分页。

## 访问与分享

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`PUT`/`DELETE` | `/acl` | 按资源的 ACL 条目 |
| `GET`/`POST`/`DELETE` | `/shares` | 只读分享链接 |
| `GET` | `/public/shares/:token` | 公开分享 |
| `GET` | `/public/shares/:token/pages/:pageId` | 公开页面 |
| `POST` | `/public/shares/:token/query` | 查询共享集合 |

访问等级为读取者（25）、编辑者（50）、管理者（75）与所有者（100）。分享链接可以过期或被撤销。

## 任务

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET`/`POST` | `/workspaces/:id/tasks` | 工作区任务 |
| `GET`/`POST` | `/folders/:id/tasks` | 文件夹任务 |
| `GET`/`PATCH`/`DELETE` | `/tasks/:taskId` | 任务详情 |
| `POST` | `/tasks/:taskId/move` | 移动任务 |
| `POST`/`DELETE` | `/tasks/:taskId/assignees[/:accountId]` | 负责人 |
| `GET`/`POST` | `/tasks/:taskId/comments` | 评论 |
| `PATCH`/`DELETE` | `/task-comments/:commentId` | 编辑或删除评论 |

任务包含优先级、截止时间、标签、附件、任务键与完成状态（完成、跳过、重复）。定时任务每五分钟运行一次，在截止前 24h、12h、6h、3h、1h、30m、15m、5m 发送提醒。

## 实时

Ideask 通过 `dev.solsynth.solarwatt` 命名空间发布 `ideask.*` 数据包：任务创建/更新/指派/提醒、文件夹/页面/集合创建/更新/删除、页面正文更新、视图变化以及集合行变化。
