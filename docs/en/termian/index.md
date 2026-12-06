---
title: Termian
description: The Solar Network terminal client
---

# Termian

**Termian** is the terminal client for Solian. It ships as a Charm-based TUI and a scriptable CLI over one authentication core, so you can browse, post and chat without leaving the terminal.

## Install

```bash
go install src.solsynth.dev/sosys/termian@latest
```

Or build from a checkout:

```bash
go build -o termian .
```

## Signing in

`termian` opens the TUI. On first run it starts the device flow:

1. Termian prints a short code and a verification URL.
2. Approve it at `id.solian.app/device` or in the Solian app.
3. The session is stored in your system keyring (falling back to a `0600` file under `$XDG_STATE_HOME/termian`).

You can also use the password/TOTP challenge flow with `termian login --password`. Guest browsing is available from the login screen with `g`.

Refresh tokens rotate automatically; access tokens are never written to disk.

## TUI

The TUI is titled **Solian Terminal** and has six tabs:

| Key | Tab | What it shows |
|-----|-----|---------------|
| `1` | Posts | Timeline, post thread, composer |
| `2` | Chat | Room list and IRC-style conversation |
| `3` | Notifications | Unread notifications and actions |
| `4` | Profile | Account, publishers, notification topics |
| `5` | Mail | Mailboxes, threads and compose |
| `6` | Drive | Files, folders and quota |

Use `/` or `Ctrl+K` for the command palette, `?` for the keybinding popup, and `Tab` to switch sections. Chat uses three columns (rooms, transcript, nicklist) with presence dots and unread markers.

## CLI

Every major action is available without the TUI:

| Command | Purpose |
|---------|---------|
| `termian feed` | Ranked timeline (`--mode`, `--cursor`) |
| `termian post <id>` | Print a post and its replies |
| `termian publish` | Publish a status, article or blog link |
| `termian reply <id>` | Reply to a post |
| `termian react <id>` | Toggle a reaction |
| `termian save <id>` / `bookmarks` | Bookmark and list bookmarks |
| `termian chats` / `chat <room-id>` | List rooms, read or send messages |
| `termian drive ls/upload/download/mkdir/rm/quota` | Manage Drive files |
| `termian mail mailboxes/list/read/send/star/delete` | Manage Postal mail |
| `termian whoami` / `refresh` / `logout` | Session commands |

Pass `--output json` to emit one compact NDJSON record per line, which makes Termian easy to script. Errors go to stderr and use stable exit codes (0 success, 1 API failure, 2 usage, 3 not signed in, 4 transport, 5 malformed response, 6 rate limited, 7 authorization denied).

## Hosted SSH mode

`termian-server` serves the same TUI over SSH using Wish. The SSH public key must be registered on your Solar Network account; the server exchanges it for a session through Stargate's `DyAccountKeyService.ExchangeSSHPublicKeyForSession`. Tokens stay in memory per connection and are never written to disk.

## Services used

Termian talks to the gateway at `https://api.solian.app` and uses Stargate (auth, accounts), Sphere (posts), Messager (chat), Drive (files), Postal (mail), Metoer (notifications) and the `/ws` websocket gateway under the `dev.solsynth.solian` namespace.

## Related pages

- [Quick Start](../solar-network/index.md) — account and platform basics
- [Postal](../solwatt/postal.md) — the mail service used by `termian mail`
- [Chat](../solar-network/chat.md) — chat features in the official app
