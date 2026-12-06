---
title: Thoughts
description: Chat with your AI companion and manage its skills
---

# Thoughts

**Thoughts** is Solar Network's AI companion. It is a conversational assistant that can read your Solar Network data and act on your behalf — send messages, schedule events, post, check in — within the skills you allow.

## Opening Thoughts

Thoughts lives in the sidebar of Solian. The main screen is a normal chat:

- Type anything in the message box to start a conversation.
- Attach images from your drive with the image button.
- Conversations are saved in the sidebar so you can return to them.

The companion's name and personality come from your account's personality agent, so different accounts may have different assistants.

## Skills

Skills are the capabilities the companion may use. Each one is a switch, and a switch that is off is a capability removed — the assistant cannot argue past it.

| Skill | What it can do |
|-------|----------------|
| Calendar | Read your calendar and add events |
| Boards | Read task boards, create and update tasks, comment |
| Messages | Read conversations and DMs, send messages as you |
| Mail | Read your inbox and send email from your address |
| Notifications | Read notifications, report unread counts, mark them read |
| Profile & standing | Read accounts, social credits and achievements |
| Daily rituals | Read your fortune and check-in, and check in for you |
| Moments & feed | Read your timeline, threads, profiles and search; post, reply and react |
| Wallet | Read balance and statistics — it cannot move money |
| Web search | Search the web from this device instead of the server |
| Web fetch | Fetch pages from this device instead of the server |

Skills that run on your device (web search and fetch) keep the server out of the loop: search engines and websites see your address, not the server's. Turning them off uses the server's own connection instead.

## AI Console

Open **AI Console** from Thoughts to configure the assistant:

| Page | Purpose |
|------|---------|
| Agents | Enable or disable agents available to your account |
| Models | See the models, providers, modalities and pricing the server offers |
| Skills | Turn device capabilities on or off and choose whether they load eagerly or on demand |
| Catalogue | Browse what the assistant can reach |
| Usage | Metered usage by hour, day and window, broken down by action, endpoint, device, address and credential |
| Billing | Outstanding usage, spending quota and settlement |
| Credentials | Issue tokens for external tools, with per-credential usage limits and currency |

### Billing

Usage is metered and settled from your wallet:

- Unpaid usage is normally charged in a daily settlement run.
- A **spending quota** can force immediate charging above a threshold; setting it to `0` leaves everything to the daily run.
- If outstanding usage is not settled, billing is **suspended** and a new run cannot start until you press **Settle unpaid usage**.

The exact per-model pricing is listed under **Models** and **Usage**.

## Privacy

- Skills only see what you grant; disabling a skill removes the capability entirely.
- Device-side search and fetch keep requests off the server.
- Credentials are shown once when created and stop working immediately when revoked.
