---
title: Plugins
description: Extend Solian with community-built plugins
---

# Plugins

Solian supports **plugins**: small JavaScript bundles that extend the app with commands, panels, notifications and automation. Plugins run locally on your device, not on the server.

## Managing plugins

Open **Settings → Plugins**. There are three ways to install:

| Source | How |
|--------|-----|
| Marketplace | Browse, install and update community plugins |
| Folder | Install a plugin folder from disk |
| Editor | Write and run a plugin inside the app |

Installed plugins can be reloaded, updated, reinstalled or removed. Reinstalling from the marketplace replaces the local copy after confirmation.

## Permissions

Before installing, Solian shows exactly what the plugin asks for. Each permission is a capability, not a warning you can dismiss later.

| Permission | Grants |
|------------|--------|
| `eventsSubscribe` | Listen to app events (navigation, lifecycle, etc.) |
| `commandsRegister` | Add slash commands and quick actions |
| `uiRender` | Render custom UI panes and widgets |
| `networkInternet` | Make HTTP requests to the internet |
| `solarNetworkApi` | Call the Solar Network API |
| `websocketSubscribe` / `websocketSend` | Read from and send to the websocket gateway |
| `sdkPostsRead` / `sdkPostsCreate` | Read and create posts |
| `sdkChatRead` / `sdkChatSend` | Read and send chat messages |
| `sdkDriveRead` / `sdkDriveWrite` | Read and write drive files |
| `sdkUserRead` | Read account and profile data |
| `notify` | Show local notifications |
| `tasksSchedule` | Schedule background tasks |

If a plugin asks for more than it needs, do not install it.

## Writing a plugin

A plugin is a JavaScript file with lifecycle hooks. A minimal example:

```js
function on_load() {
  notify("Hello", "from my plugin!");
}
```

`notify(title, body)` is one of the bundled APIs. Others cover network requests, websocket subscriptions, drive access, command registration and UI panes. The editor includes the API reference and lets you run the plugin immediately.

## Safety

- Plugins are not sandboxed against the permissions you grant. Treat an installed plugin like an extension you trust.
- The marketplace package preview shows the requested permissions, package size and homepage before installation.
- Removing a plugin removes its registered commands and UI. Its local data is not uploaded anywhere.
