---
title: Termian
description: Solar Network 的终端客户端
---

# Termian

**Termian** 是 Solian 的终端客户端。它同时提供基于 Charm 的 TUI 和可脚本化的 CLI，两者共用同一套认证核心，让你不用离开终端就能浏览、发帖和聊天。

## 安装

```bash
go install src.solsynth.dev/sosys/termian@latest
```

或者在仓库中构建：

```bash
go build -o termian .
```

## 登录

直接运行 `termian` 会打开 TUI。首次运行会进入设备码流程：

1. Termian 显示一个短码和验证地址。
2. 在 `id.solian.app/device` 或 Solian 应用中批准。
3. 会话保存在系统钥匙串中（无法使用时回退到 `$XDG_STATE_HOME/termian` 下的 `0600` 文件）。

也可以使用 `termian login --password` 走密码/TOTP 挑战流程。登录界面按 `g` 可以以游客身份浏览。

刷新令牌会自动轮换；访问令牌不会写入磁盘。

## TUI

TUI 标题为 **Solian Terminal**，包含六个标签页：

| 按键 | 标签页 | 内容 |
|------|--------|------|
| `1` | 帖子 | 时间线、帖子讨论串、编辑器 |
| `2` | 聊天 | 聊天室列表与 IRC 风格会话 |
| `3` | 通知 | 未读通知与操作 |
| `4` | 资料 | 账号、发布者、通知主题 |
| `5` | 邮件 | 邮箱、会话与撰写 |
| `6` | 网盘 | 文件、文件夹与配额 |

按 `/` 或 `Ctrl+K` 打开命令面板，按 `?` 查看快捷键，按 `Tab` 切换分区。聊天界面为三栏（聊天室、消息、成员），带在线状态点和未读标记。

## CLI

所有主要操作都可以脱离 TUI 使用：

| 命令 | 用途 |
|------|------|
| `termian feed` | 排名时间线（`--mode`、`--cursor`） |
| `termian post <id>` | 输出帖子与回复 |
| `termian publish` | 发布状态、文章或博客链接 |
| `termian reply <id>` | 回复帖子 |
| `termian react <id>` | 切换表情反应 |
| `termian save <id>` / `bookmarks` | 收藏与列出收藏 |
| `termian chats` / `chat <room-id>` | 列出聊天室、读取或发送消息 |
| `termian drive ls/upload/download/mkdir/rm/quota` | 管理网盘文件 |
| `termian mail mailboxes/list/read/send/star/delete` | 管理 Postal 邮件 |
| `termian whoami` / `refresh` / `logout` | 会话命令 |

使用 `--output json` 会按行输出紧凑的 NDJSON 记录，便于脚本处理。错误写入 stderr，并使用稳定的退出码（0 成功、1 API 失败、2 用法错误、3 未登录、4 传输失败、5 响应格式错误、6 触发限流、7 授权失败）。

## 托管 SSH 模式

`termian-server` 使用 Wish 通过 SSH 提供同一套 TUI。SSH 公钥必须已注册到你的 Solar Network 账号；服务器会通过 Stargate 的 `DyAccountKeyService.ExchangeSSHPublicKeyForSession` 用它换取会话。令牌仅保存在每个连接的内存中，不会写入磁盘。

## 使用的服务

Termian 连接 `https://api.solian.app` 网关，使用 Stargate（认证、账号）、Sphere（帖子）、Messager（聊天）、Drive（文件）、Postal（邮件）、Metoer（通知）以及 `dev.solsynth.solian` 命名空间下的 `/ws` WebSocket 网关。

## 相关页面

- [快速开始](../solar-network/index.md) —— 账号与平台基础
- [Postal](../solwatt/postal.md) —— `termian mail` 使用的邮件服务
- [聊天](../solar-network/chat.md) —— 官方应用中的聊天功能
