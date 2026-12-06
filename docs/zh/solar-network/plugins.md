---
title: 插件
description: 用社区插件扩展 Solian
---

# 插件

Solian 支持**插件**：用 JavaScript 编写的小型扩展包，可以为应用添加命令、面板、通知与自动化。插件在本地设备上运行，不经过服务器。

## 管理插件

打开 **设置 → 插件**。安装方式有三种：

| 来源 | 方式 |
|------|------|
| 市场 | 浏览、安装并更新社区插件 |
| 文件夹 | 从磁盘安装插件文件夹 |
| 编辑器 | 在应用内编写并运行插件 |

已安装的插件可以重新加载、更新、重装或移除。从市场重装时，确认后会替换本地副本。

## 权限

安装前，Solian 会明确列出插件申请的权限。每项权限都是一种能力，不是事后可以忽略的提示。

| 权限 | 授予内容 |
|------|----------|
| `eventsSubscribe` | 监听应用事件（导航、生命周期等） |
| `commandsRegister` | 添加斜杠命令与快捷操作 |
| `uiRender` | 渲染自定义面板与组件 |
| `networkInternet` | 向互联网发起 HTTP 请求 |
| `solarNetworkApi` | 调用 Solar Network API |
| `websocketSubscribe` / `websocketSend` | 读取和发送 WebSocket 网关消息 |
| `sdkPostsRead` / `sdkPostsCreate` | 读取和发布帖子 |
| `sdkChatRead` / `sdkChatSend` | 读取和发送聊天消息 |
| `sdkDriveRead` / `sdkDriveWrite` | 读取和写入网盘文件 |
| `sdkUserRead` | 读取账号与资料数据 |
| `notify` | 显示本地通知 |
| `tasksSchedule` | 安排后台任务 |

如果插件申请了明显超出其用途的权限，请不要安装。

## 编写插件

插件是带有生命周期钩子的 JavaScript 文件。最小示例：

```js
function on_load() {
  notify("你好", "来自我的插件！");
}
```

`notify(title, body)` 是内置 API 之一。其他 API 覆盖网络请求、WebSocket 订阅、网盘访问、命令注册与 UI 面板。编辑器内置 API 参考，也可以直接运行插件。

## 安全

- 插件只受你授予的权限限制，没有额外的隔离。请把已安装的插件当作你信任的扩展。
- 市场包预览会在安装前显示申请的权限、包大小和主页。
- 移除插件时，它注册的命令和界面会一起移除，本地数据也不会被上传到任何地方。
