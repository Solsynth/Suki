---
title: MaidCafe
description: MaidKit 的云控制面与主机守护进程
---

# MaidCafe

**MaidCafe** 是 [MaidKit](index.md) 的可选后端，由两部分组成：

- **MaidCafe Cloud** —— 多租户控制面，负责守护进程注册、指标、通知、webhook、终端中继与配额。
- **MaidCafe 守护进程** —— 每台主机上的轻量代理，负责采集指标并执行原生操作，只主动向外连接。

第三个二进制 `maidkit-priv` 是用于特权文件、systemd、软件包与防火墙操作的 root 助手。

云端不会主动连接守护进程。守护进程向外发布指标，并轮询获取 webhook 与终端任务，因此不需要开放任何入站端口。

## 安装守护进程

可以在服务器详情的 **Cafe** 标签页让 MaidKit 代为安装：

1. 打开服务器，切换到 **Cafe**，点击 **安装守护进程**。
2. 选择下载通道并确认 root 安装。
3. MaidKit 会通过 SSH 执行安装脚本：下载包、创建服务用户、安装二进制与配置、启用 systemd 单元并检查健康状态。

安装使用 `sudo`；安装前会列出每一步。**更新 MaidCafe** 与**卸载**也在同一标签页，**查看守护进程日志**会打开 journal。

## 云控制台

MaidKit 中的 **MaidCafe Cloud** 标签页（以及托管的网页控制台）用于管理整个舰队：

| 区域 | 用途 |
|------|------|
| 连接 | 注册守护进程，查看在线/离线、最后出现时间与指标，重命名或移除 |
| 守护进程 | 单个守护进程详情：容器、操作、日志、动作 |
| 凭据 | 面向 CI/CD 的作用域令牌，可限制守护进程/主机/动作 |
| 工作区配额 | 最大守护进程数、轮询间隔与指标保留时间 |
| 通知 | 收件箱、未读筛选、全部标记已读 |
| 偏好 | 按主题设置正常/静默/拒绝，可覆盖到单个守护进程并发送测试通知 |

注册守护进程会返回**一次性密钥**与配置片段。密钥之后不会再次显示；如果泄露，请在控制台轮换。

云端操作只会修改元数据与凭据。由于不存在云端到守护进程的控制通道，守护进程会通过轮询领取 webhook 与终端请求。

## 守护进程配置

守护进程使用 TOML 配置（`--config` 或 `CONFIG_PATH`）。主要配置组：

| 配置组 | 作用 |
|--------|------|
| `[daemon]` | ID、传输方式（`http`/`stdio`）、监听地址、指标密钥、间隔、保留时间、云地址与云密钥 |
| `[[daemon.webhooks]]` | 具名 webhook，包含 HMAC 密钥与要执行的命令 |
| `[[daemon.actions]]` | 暴露给 MaidKit 与 CI 的具名脚本，包含工作目录、用户、环境、超时与通知开关 |
| `[[daemon.jobs]]` | 定时任务（在守护进程配置中设置；MaidKit 不提供任务编辑器） |
| `[[daemon.alarms]]` | CPU、内存、磁盘与容器离线告警，包含阈值与冷却时间 |
| `[[daemon.logAlerts]]` | 日志模式告警 |
| `[daemon.terminal]` | 启用终端端点、密钥、用户、允许来源与中继 |
| `[daemon.files]` | 文件 API 根目录、特权写入与助手配置 |
| `[daemon.priv]` | `maidkit-priv` 集成 |

默认监听地址为 `127.0.0.1:8747`；需要远程访问时请通过反向代理或 Tailscale 暴露。默认云地址为 `https://mkc.solsynth.dev`；托管网页控制台为 `https://mkw.solsynth.dev`。

使用反向代理接入守护进程时，gRPC 仍需要明文 HTTP/2。在 Caddy 中必须为反向代理路由添加 `transport http { versions h2c 2 }`，否则代理无法协商 gRPC。SSH 传输会直接连接守护进程端口，并在守护进程运行时使用 gRPC。

## 守护进程 API

守护进程提供一组小型 HTTP API：

| 区域 | 端点 |
|------|------|
| 健康 | `GET /health`、`/api/v1/health`、`/api/v1/metrics` |
| 流 | `GET /api/v1/stream`（SSE） |
| 清单 | `/api/v1/containers`、`/images`、`/processes`、`/systemd`、`/runtimes`、`/database-metrics` |
| 操作 | `/api/v1/containers/:id/{start,stop,restart,pause,unpause,kill,remove,pull,update}`、`/processes/:pid/kill`、`/systemd/:unit/:action`、`/compose/:project/:action` |
| Compose | `/api/v1/compose/stacks`、`/scan`、`/:project` |
| 主机 | `/api/v1/packages/:action`、`/api/v1/firewall/:action` |
| 文件 | `/api/v1/files/{roots,list,stat,content,read,write,mkdir,move,copy,delete}` |
| 终端 | `GET /api/v1/terminal`（WebSocket）、`/api/v1/terminal/sessions` |
| 钩子 | `/api/v1/webhooks/:name`（HMAC）、`/api/v1/actions/:name` |
| 通知 | `/api/v1/notifications`、`/notifications/test` |

SSE 流会发送 `hello`、`metric`、`containers`、`images`、`processes`、`systemd`、`runtimes`、`databaseMetrics` 与 `logs`，每 15 秒发送一次 ping。

### WebSocket 终端

```
GET /api/v1/terminal?shell=/bin/bash&user=deploy&cols=120&rows=40
```

- 凭据通过子协议 `maidcafe.terminal.<base64url 密钥>` 传递；原生客户端也可以使用 `Authorization: Bearer`。
- 帧类型包括 `hello`、PTY 输入输出、`resize`、`exit` 与 `error`。
- 中继终端使用云端路径 `/api/daemons/{id}/terminal`；守护进程会连接 `/api/daemons/{id}/terminal/agent`。

### SSH stdio 传输

当 `transport = "stdio"` 时，MaidKit 通过 SSH 启动 `maidcafe-daemon`，并交换按行分隔的 JSON：

```json
{"type":"request","id":"1","action":"health"}
{"type":"request","id":"2","action":"action","name":"backup","body":{"job":"incremental"}}
```

## 安全模型

- 指标与文件路由使用指标/文件密钥；修改操作还会携带 `X-MaidCafe-Signature`（对原始请求体做 HMAC-SHA256）。
- Webhook 与动作使用 HMAC 签名；守护进程从不把请求体当作 shell 语法执行，使用固定绝对命令并避免 `sh -c`。
- 文件 API 通过 `os.Root` 限制在配置的根目录内；特权写入通过 `maidkit-priv` 与 root 拥有的配置文件完成。
- `maidkit-priv` 支持文件写入/创建目录/删除、systemd 动词、软件包安装/升级/移除与防火墙规则，并拒绝配置之外的操作。
- 经云端中继的终端流量会在云端中继处解密；审计日志只记录会话摘要，不记录终端内容。
- 访问容器 root 存储需要 `sudo -n` 或特权助手；缺少时 MaidKit 会显示 sudo 指南。

## 通知

云端通知主题包括：

`daemon.alarm.container_down`、`daemon.alarm.cpu_percent`、`daemon.alarm.disk_used_percent`、`daemon.alarm.memory_used_percent`、`daemon.disconnected`、`daemon.reconnected`、`daemon.notification`、`test.notification`、`user.request`、`webhook.failure` 与 `webhook.success`。

配置后还会投递守护进程侧的 `daemon.log_alert` 与 `job.failure`。每个主题可以设置为**正常**（推送 + 历史）、**静默**（仅历史）或**拒绝**（丢弃）。

## 配额与保留

工作区配额控制最大守护进程数、轮询间隔与指标保留时间。云端会把有效配额同时告知工作区成员与守护进程，以便自我调节。指标与日志按套餐保留；只有明确标记为托管的容器与 Compose 项目才会上传日志。

## 相关页面

- [MaidKit](index.md) —— 客户端
- [Valve](../solwatt/valve.md) —— 工作区成员与配额
- [Flywheel](../solwatt/flywheel.md) —— MaidKit 保存加密保险库备份的位置
- [Persona](../solwatt/persona.md) —— Solar Network AI 背后的智能体运行时
