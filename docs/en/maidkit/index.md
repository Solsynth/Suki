---
title: MaidKit
description: SSH server manager and operations workspace
---

# MaidKit

**MaidKit** is a calm, cross-platform SSH server manager and operations workspace. Day-to-day management is **100% SSH-based**: nothing has to be installed on your hosts. When you want fleet-wide metrics, alarms and push notifications, the optional [MaidCafe](maidcafe.md) cloud layer adds a lightweight, outbound-only daemon.

## Platforms

MaidKit runs on macOS, Windows, Linux, iOS/iPadOS, Android and the web. Native builds get the full feature set; the browser build connects through MaidCafe daemons or the cloud relay because browsers cannot open raw SSH sockets.

| Capability | Desktop | Mobile | Web |
|------------|---------|--------|-----|
| SSH | Yes | Yes | No (use MaidCafe) |
| Serial console | macOS | No | Read-only |
| SFTP files | Yes | Yes | Daemon file API |
| Terminal renderer | libghostty | libghostty | xterm3 |
| Containers | Yes | Yes | Read + daemon |
| Port forwarding / firewall / packages | Yes | Yes (SSH) | No |
| Local MCP server | Yes | Yes | No |

## Vault

Everything lives in a **vault** — an encrypted local database selected on first launch:

- **Create your vault** or open an existing `.maidkit` file.
- Unlock with a password; biometric unlock can wrap the data key.
- Vault encryption uses AES-GCM 256 with PBKDF2 (310,000 iterations).
- Multiple vaults are supported, and a vault can be moved between folders.
- **Cloud sync** stores an encrypted backup of the vault in Solar Network Flywheel (see below).

## Servers and connections

Open **Dashboard → Add server** and choose a connection type:

- **SSH** — host, port, username, password or private key, key passphrase.
- **Serial port** — device path, baud rate, data bits, stop bits, parity and flow control (macOS host channel).
- **MaidCafe daemon** — connect through an installed daemon instead of SSH.

SSH connections support **jump hosts**, **HTTP CONNECT** and **SOCKS5** proxies, **tags**, environment variables, initial snippets, an initial file-manager path, host-key verification, and optional metric collection. The dashboard shows connection state, ping, load, memory and uptime, with compact or detailed views and manual ordering.

The server detail page adds tabs for **Activity** (live CPU/memory/network/disk), **Processes**, **Runtimes**, **Services**, **Web**, **Databases**, **Containers**, **Images**, **Crontab**, **Packages**, **Firewall** and **Port forwarding**.

## Terminal

Each tab owns a split-pane layout. Terminals, files, databases and editors share one tab workspace: drag tabs to reorder them, split panes inside a tab, launch actions from the inline command palette, and restore the previous workspace layout when the app relaunches. Shortcuts include `Cmd/Ctrl+T` (new tab), `Cmd/Ctrl+D` (split right), `Cmd/Ctrl+1…9` (jump to tab) and `Shift+Tab` for the session-actions palette.

- Native terminals use **MaidTerm** over libghostty; the web uses xterm3.
- **tmux** integration: use tab-level tmux sessions or tmux control mode, run terminals inside tmux, detach/attach, switch windows, keep sessions alive when a tab closes, and pick a session when attaching.
- **sudo autofill** fills the saved password on prompt.
- Keyword highlighting, cursor animation, find, select-to-copy, Shift+Insert paste and a mobile key deck.
- OSC 52 clipboard, OSC 7 working directory and desktop notifications (native only).
- Port forwarding: local listener, remote listener and SOCKS5, with auto-start.

## Files

- Dual-pane SFTP browser with favorites, hidden files and search.
- Drag-and-drop uploads, recursive folder uploads, pause/resume/cancel, and configurable conflict handling (ask, overwrite, keep both).
- ZIP/TAR.GZ archive and extract actions.
- A syntax-highlighted editor with format and lint for JSON, YAML and TOML; files over 1 MB are not editable in place.
- On the web, files go through the MaidCafe file API; SFTP-only actions such as `chmod`/`chown` are unavailable.

## Administration

| Area | What MaidKit manages |
|------|----------------------|
| Services | systemd units: start, stop, restart, reload, enable/disable, logs |
| Web | Nginx and Caddy sites: edit config, validate, save and reload, TLS state, logs |
| Databases | PostgreSQL and MySQL/MariaDB: backup, restore, maintenance, performance metrics |
| Crontab | Add and edit standard five-field jobs |
| Packages | Search, install, remove and upgrade packages |
| Firewall | UFW and firewalld edits; nftables and iptables read-only views |
| Containers | Docker and Podman: start/stop/restart/pause/kill, logs, stats, inspect, exec, image pull and prune |
| Compose | Scan stacks, update images, recreate services, update all stacks |
| Projects | Portable collections of servers, compose stacks, folders, services and containers, exportable as a TOML catalog |

## Snippets

Snippets are saved shell scripts that run on one or many servers with live output. Mark a snippet **Dangerous** to require a second confirmation, or hide it from terminal autocomplete. The agent and the session palette can run snippets too.

## AI agent

The **Agent** tab runs tasks on your servers after you approve them:

- Providers: Solar Network Personality (managed by Solarpass), OpenAI, DeepSeek, OpenRouter or a local Ollama. Models are discovered automatically from the selected provider, and reasoning effort can be adjusted for each task.
- Tools: run commands, read/write/delete files, create and run snippets, fetch skills.
- Approval policy: **Always ask**, **Auto-review** or **Auto-approve**, with a review step before commands execute.
- Attach files, screenshots and logs; mention servers, skills and snippets.
- **Skills** can be installed from the Vercel agent-skills registry.
- **MCP servers** can be added by command or imported from a VS Code/Claude Desktop config.

MaidKit also runs a **local MCP server** on `http://127.0.0.1:8746/sse` so other agents can drive it. Every action from another agent goes through the approval policy, with a dialog shown on the machine.

## Solar Network integration

Sign in with Solarpass from **Settings → Solar Network**:

- Native builds use authorization code + PKCE; Windows/Linux use a loopback callback; the web uses the device flow.
- **Cloud sync** uploads an encrypted `.mkb` archive to Flywheel under the `dev.solsynth.maidkit` app as immutable blob revisions. Conflicts ask whether to use the cloud or local copy; a damaged remote copy can be overwritten.
- **MaidCafe Cloud** uses your Solarpass account and workspace membership (see [MaidCafe](maidcafe.md)).
- **Solar Network AI** uses Persona and reports usage and billing in settings.
- Push notifications are delivered through Metoer/Ring on supported platforms; the in-app notification feed works everywhere.

## Backup and import

- **Export encrypted backup** produces a portable `.mkb` archive; import can create a new vault or replace the current one.
- **Connection export** supports JSON (redacted or passphrase-protected) and CSV (always redacted).
- **Connection import** understands MaidKit JSON, OpenSSH config, FinalShell, XShell, SecureCRT, MobaXterm and PuTTY.

## Settings worth knowing

- **Connections → Collect host metrics** turns all SSH probes and daemon polling off in one switch.
- **Connections → Connect saved servers on startup** and **Restore last workspace on startup**.
- **Appearance**: dashboard density, UI font and scale, window opacity, close-to-tray, and **screen-share privacy mode** (hides server addresses and other sensitive values on screen).
- **Terminal** themes, fonts, tmux and clipboard behaviour.
- **Storage** vaults, cloud sync, biometric unlock and backups.
- **Updates** use Solsynth Express with stable/rolling channels; the **What's New** sheet shows release highlights.

## Security

- SSH host keys are verified and changes are flagged.
- Credentials are encrypted with the vault key, never stored in plaintext in the database.
- MaidCafe daemons accept only their own secrets, sign mutations with HMAC, and never use `sh -c`.
- The cloud never opens an inbound connection to a daemon; daemons poll for work.
- A cloud-relayed terminal is decrypted at the relay by design.

## Related

- [MaidCafe](maidcafe.md) — the cloud control plane and on-host daemon
- [Solar Network](../solar-network/index.md) — accounts, workspaces and the rest of the platform
- [Persona](../solwatt/persona.md) — the agent runtime behind Solar Network AI
