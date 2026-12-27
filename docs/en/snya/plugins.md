---
title: Plugins and MCP
description: Extend Snya with script plugins, MCP servers and on-demand tools
---

# Plugins and MCP

Everything the companion can run on this machine is a plugin: a script plugin installed by the user or an MCP server the user connects. The account's own Solar Network tools (moments, messages, notifications, calendar, rituals, profile, wallet, mail and boards) and the server's web search and fetch tools are not duplicated as client plugins.

A plugin owns three things: the tools the model may call, the system prompt text that explains them, and the settings switch that grants it. A switched-off plugin is not offered to the model at all.

For the server-side runtime, see [Persona](../solwatt/persona.md). Script and MCP plugins are not available in the web build.

## Eager and on-demand tools

A plugin's tools either ride on every run or load only when the model asks for them by name through `list_skills`. Loading only on demand keeps large or rarely used tool sets from spending context on every request; script and MCP plugins are registered this way.

## Replacing server tools

A plugin can declare `overrides`, a map from a server tool name to the local tool that replaces it. When the plugin is loaded, the server drops its own copy of that tool for the run and offers the plugin's implementation instead. An override must name a tool the plugin actually provides.

Only loaded plugins override anything. Enabling an on-demand plugin changes nothing until the model loads it, and a skill is hidden from `list_skills` only when every tool it adds has been replaced.

## Script plugins

A script plugin is a folder with `manifest.json` and a JavaScript entry script:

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

Install it by copying the folder into the app's plugin directory (`{appSupport}/plugins`) and restarting Snya. The plugin appears in settings with its own switch. Scripts run in an isolated QuickJS sandbox with their own permissions and a quarantine for plugins that crash on load. Handlers run synchronously; use a host API when a tool needs the network.

## MCP servers

Open **Settings → Connections**, enter a name, an HTTP(S) endpoint and an optional access token, and save. The server appears among plugin switches, and its tools load by name once the model asks for them.

Snya is an MCP client over Streamable HTTP. It caches each server's tool list, refreshes it at startup, after a change, after the switch is turned on, and on demand from the row, and forwards the model's calls back to the server they came from. If a refresh fails, the last working listing is kept and the failure is recorded.

**Paste JSON config** accepts the file another client already has: `mcpServers` from Claude Desktop, Cursor, Windsurf or `.mcp.json`, and `servers` from VS Code. It adds the HTTP(S) servers, including bearer tokens. Unsupported entries are reported by name:

- A `command` entry is a stdio server. Snya does not launch child processes, so it is skipped.
- Headers beyond `Authorization` are dropped; a connection carries only a token.

Tokens are stored in the keychain, never in the preferences that hold the server list, and the account's Solar Network token is never sent to an MCP server.

### Tool naming

Two servers may both expose a tool named `search`. Snya registers every MCP tool under a flat name shaped as `mcp_<server>_<tool>`, sanitized for the provider and capped at 48 characters. The original server tool name is kept for dispatch, so the call reaches the server unchanged.

Tool descriptions are the server author's text and reach the model; Snya's prompt tells the model where they came from. Locally provided tool names are namespaced again by Personality Core with a `local_` prefix before the model sees them.
