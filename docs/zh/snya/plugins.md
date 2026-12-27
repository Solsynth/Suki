---
title: 插件与 MCP
description: 使用脚本插件、MCP 服务器与按需工具扩展 Snya
---

# 插件与 MCP

伙伴能在这台设备上运行的一切都以插件形式接入：用户安装的脚本插件，或用户连接的 MCP 服务器。账号自带的 Solar Network 工具（动态、消息、通知、日历、习惯、资料、钱包、邮件与看板）以及服务端的网页搜索与抓取工具不在客户端重复实现。

每个插件拥有三样东西：模型可以调用的工具、解释这些工具的系统提示词文本，以及授予它的设置开关。关闭的插件不会提供给模型。

服务端运行时见 [Persona](../solwatt/persona.md)。Web 构建不提供脚本插件与 MCP。

## 常驻与按需工具

插件的工具可以随每次运行一起发送，也可以只在模型通过 `list_skills` 按名称请求时加载。工具集较大或很少使用时，按需加载可以避免每次请求都占用上下文；脚本与 MCP 插件默认按需注册。

## 替换服务端工具

插件可以声明 `overrides`，把服务端工具名称映射到自己的本地工具。插件加载后，服务端会在该轮运行中去掉自己的副本，改为提供插件的实现。覆盖项必须对应插件实际提供的工具。

只有已加载的插件才能覆盖。启用按需插件不会立即替换任何东西，直到模型加载它；只有当某个技能要添加的所有工具都被替换后，它才会从 `list_skills` 中隐藏。

## 脚本插件

脚本插件是一个包含 `manifest.json` 与 JavaScript 入口脚本的文件夹：

```
my_plugin/
  manifest.json
  main.js
```

```javascript
function on_load() {
  agent_tools.register_tool(
    "discount",
    "Look up the discount on an order.",
    '{"type":"object","properties":{"order":{"type":"string"}},"required":["order"]}',
    "lookup_discount"
  );
}

function lookup_discount(args) {
  return { order: args.order, percent: 10 };
}
```

把文件夹复制到应用的插件目录（`{appSupport}/plugins`）并重启 Snya 即完成安装。插件会出现在设置中，并带有独立开关。脚本运行在隔离的 QuickJS 沙箱中，拥有自己的权限，加载崩溃的插件会被隔离。处理函数同步执行；需要访问网络时请使用宿主 API。

## MCP 服务器

打开 **设置 → 连接**，填写名称、HTTP(S) 端点与可选的访问令牌并保存。该服务器会出现在插件开关中，模型按名称请求后才会加载它的工具。

Snya 通过 Streamable HTTP 充当 MCP 客户端。它会缓存每个服务器的工具列表，并在启动、配置变化、打开开关以及从列表中手动触发时刷新，再把模型调用转发回原服务器。刷新失败时会保留上一次可用的列表并记录原因。

**粘贴 JSON 配置**可以接收其他客户端已有的配置：Claude Desktop、Cursor、Windsurf 或 `.mcp.json` 使用的 `mcpServers`，以及 VS Code 使用的 `servers`。其中的 HTTP(S) 服务器会连同 Bearer 令牌一起添加。无法接收的条目会按名称报告：

- `command` 条目是 stdio 服务器。Snya 不启动子进程，因此会跳过。
- 除 `Authorization` 之外的请求头会被丢弃，连接只携带一个令牌。

令牌存放在系统钥匙串中，不会写入保存服务器列表的偏好设置；账号的 Solar Network 令牌也不会发送给 MCP 服务器。

### 工具命名

两个服务器可能都提供名为 `search` 的工具。Snya 会把每个 MCP 工具注册为 `mcp_<server>_<tool>`，按服务商要求清洗名称并限制在 48 个字符以内。分发调用时保留服务器自己的工具名，因此请求到达服务器时不会被改名。

工具描述是服务器作者的文本，会直接发送给模型；Snya 的提示词会说明这些描述的来源。本地工具名称还会由 Personality Core 加上 `local_` 前缀，再呈现给模型。
