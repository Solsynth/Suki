---
title: Permission System
description: "Solar Network uses a fine-grained, attribute-based permission model. Mutating endpoints declare the permission key they need, and Stargate checks the actor's…"
---

# Permission System

Solar Network uses a fine-grained, attribute-based permission model. Mutating endpoints declare the permission key they need, and Stargate checks the actor's permission nodes before the request is allowed.

## Architecture

```
Client request
  → Bearer/cookie/query authentication (Stargate DyAuthService)
  → Permission check (OAuth scope gate, superuser bypass, node lookup)
  → Service handler
```

Only Stargate validates tokens and owns the permission graph. Other LightHouse services call Stargate over mTLS gRPC, so every service enforces the same rules.

## Permission Keys

Convention: `{domain}.{resource}.{action}`

Examples:

- `posts.create`
- `chat.messages.delete`
- `wallets.balance.modify`

### Full list

The authoritative list is the live manifest at `GET /.well-known/permissions`. As of the current deployment it contains 282 keys:

| Domain | Keys |
|--------|------|
| Account | `account.authorized.apps.manage`, `account.connections`, `account.contacts.manage`, `account.devices.manage` |
| Accounts | `accounts.board.manage`, `accounts.delete`, `accounts.manage`, `accounts.profile.board`, `accounts.profile.board.manage`, `accounts.statuses.create`, `accounts.statuses.update`, `accounts.view` |
| Ads | `ads.leaderboard.view`, `ads.manage` |
| Affiliations | `affiliations.manage`, `affiliations.results.manage` |
| App | `app.products.create`, `app.products.delete`, `app.products.update` |
| Auth & Security | `auth.api.keys.manage`, `auth.apps.authorize`, `auth.factors.manage`, `auth.recover`, `auth.sessions.manage` |
| Automod | `automod.rules.manage`, `automod.rules.test` |
| Boards | `boards.create`, `boards.delete`, `boards.update`, `boards.view` |
| Bot accounts | `bot.accounts.chat.manage`, `bot.accounts.create`, `bot.accounts.delete`, `bot.accounts.keys.manage`, `bot.accounts.update` |
| Cache | `cache.scrap` |
| Calendar | `calendar.checkin.manage`, `calendar.events.create`, `calendar.events.delete`, `calendar.events.update`, `calendar.subscriptions.manage` |
| Chat | `chat.call.end`, `chat.call.invite`, `chat.call.kick`, `chat.call.mute`, `chat.call.start`, `chat.create`, `chat.delete`, `chat.e2ee.manage`, `chat.groups.manage`, `chat.invites.manage`, `chat.members.kick`, `chat.members.manage`, `chat.members.timeout`, `chat.messages.create`, `chat.messages.delete`, `chat.messages.react`, `chat.messages.update`, `chat.pins.manage`, `chat.read.all`, `chat.sync`, `chat.update` |
| Social credits | `credits.manage`, `credits.validate.perform` |
| Custom apps | `custom.apps.create`, `custom.apps.delete`, `custom.apps.secrets.manage`, `custom.apps.update` |
| Developer projects | `dev.projects.create`, `dev.projects.delete`, `dev.projects.update` |
| Developers | `developers.create`, `developers.manage` |
| Domains | `domain.trust.create`, `domain.trust.delete`, `domain.trust.update`, `domain.trust.validate` |
| E2EE | `e2ee.devices.manage`, `e2ee.keys.manage`, `e2ee.mls.manage` |
| Emails | `emails.send` |
| Fediverse | `fediverse.keys.manage`, `fediverse.moderation.check`, `fediverse.moderation.rules.manage` |
| Files | `files.upload` |
| Flywheel | `flywheel.apps.manage`, `flywheel.blobs.delete`, `flywheel.blobs.manage`, `flywheel.view` |
| Livestreams | `live.streams.awards`, `live.streams.chat.moderate`, `live.streams.create`, `live.streams.delete`, `live.streams.egress`, `live.streams.end`, `live.streams.hls`, `live.streams.pin`, `live.streams.start`, `live.streams.thumbnail`, `live.streams.update` |
| Location | `location.pins.create`, `location.pins.delete`, `location.pins.update` |
| Meetings | `meet.complete`, `meet.create`, `meet.delete`, `meet.join`, `meet.pin.manage`, `meet.update`, `meet.visibility.update` |
| Merchants | `merchants.manage`, `merchants.settlements.manage` |
| Mini apps | `mini.apps.create`, `mini.apps.delete`, `mini.apps.package.upload`, `mini.apps.update`, `mini.apps.view` |
| Nearby | `nearby.presence.manage`, `nearby.resolve` |
| NFC | `nfc.admin.manage`, `nfc.tags.claim`, `nfc.tags.create`, `nfc.tags.delete`, `nfc.tags.lock`, `nfc.tags.update` |
| Notable days | `notable.days.create`, `notable.days.delete`, `notable.days.update` |
| Notifications | `notifications.preferences.manage`, `notifications.put`, `notifications.read.all`, `notifications.send`, `notifications.sop.subscribe`, `notifications.subscriptions.manage` |
| Orders | `orders.create`, `orders.pay`, `orders.payouts.manage`, `orders.update`, `orders.view` |
| Permissions | `permissions.cache.manage`, `permissions.check`, `permissions.groups.check`, `permissions.groups.manage`, `permissions.manage` |
| Post collections | `post.categories.manage`, `post.categories.subscribe`, `post.collections.create`, `post.collections.delete`, `post.collections.posts.manage`, `post.collections.update`, `post.subscriptions.manage` |
| Posts | `posts.award`, `posts.batch.delete`, `posts.batch.visibility`, `posts.bookmark`, `posts.boost`, `posts.create`, `posts.create.blog`, `posts.delete`, `posts.lock`, `posts.moderate`, `posts.pin`, `posts.publish`, `posts.react`, `posts.sponsor`, `posts.tags.assign`, `posts.tags.claim`, `posts.tags.create`, `posts.tags.delete`, `posts.tags.event`, `posts.tags.protect`, `posts.tags.update`, `posts.update`, `posts.view` |
| Presence | `presences.activity.manage`, `presences.artwork.manage`, `presences.manage`, `presences.scan` |
| Progression | `progression.achievements.manage`, `progression.badges.manage`, `progression.quests.manage`, `progression.sync` |
| Publishers | `publishers.create`, `publishers.delete`, `publishers.domains.manage`, `publishers.features.manage`, `publishers.fediverse.manage`, `publishers.invites.manage`, `publishers.members.manage`, `publishers.moderate`, `publishers.rewards.resettle`, `publishers.rewards.settle`, `publishers.subscriptions.manage`, `publishers.update` |
| Punishments | `punishments.create`, `punishments.delete`, `punishments.update`, `punishments.view` |
| Quotas | `quotas.manage` |
| Quotes | `quotes.authorization.manage` |
| Realms | `realms.boosts.manage`, `realms.create`, `realms.delete`, `realms.invites.manage`, `realms.labels.manage`, `realms.members.manage`, `realms.moderate`, `realms.permissions.manage`, `realms.update` |
| Relationships | `relationships.alias.manage`, `relationships.block.manage`, `relationships.close.friends.manage`, `relationships.create`, `relationships.delete`, `relationships.friends.manage`, `relationships.inspect`, `relationships.mute.manage`, `relationships.sync`, `relationships.update` |
| Rewind | `rewind.create` |
| Stickers | `stickers.content.update`, `stickers.create`, `stickers.delete`, `stickers.packs.create`, `stickers.packs.delete`, `stickers.packs.order`, `stickers.packs.own`, `stickers.packs.update`, `stickers.update` |
| Subscription gifts | `subscription.gifts.cancel`, `subscription.gifts.purchase`, `subscription.gifts.redeem`, `subscription.gifts.send` |
| Subscriptions | `subscriptions.activate`, `subscriptions.cancel`, `subscriptions.checkout`, `subscriptions.create`, `subscriptions.groups.manage`, `subscriptions.order.manage` |
| Surveys | `surveys.answer`, `surveys.archive`, `surveys.clone`, `surveys.create`, `surveys.delete`, `surveys.publish`, `surveys.subscribe`, `surveys.update` |
| Tasks | `tasks.assignments.manage`, `tasks.comments.manage`, `tasks.create`, `tasks.delete`, `tasks.integrations.manage`, `tasks.update`, `tasks.view` |
| Tests | `tests.manage`, `tests.review`, `tests.take` |
| Tickets | `tickets.assign`, `tickets.create`, `tickets.delete`, `tickets.messages.create`, `tickets.oncall.manage`, `tickets.status.update`, `tickets.update` |
| Timelines | `timelines.feedback`, `timelines.reset`, `timelines.weights.manage` |
| Translation | `translation.manage` |
| Wallet | `wallets.balance.modify`, `wallets.create`, `wallets.delete`, `wallets.funds.manage`, `wallets.manage`, `wallets.public.id.manage`, `wallets.transactions.manage`, `wallets.transfer.requests.manage` |
| Workspaces | `workspaces.create`, `workspaces.delete`, `workspaces.members.manage`, `workspaces.plans.manage`, `workspaces.update`, `workspaces.view` |

## OAuth Scope Filtering

When a request comes from an OAuth session, the token's scopes are checked against the required permission keys:

| Scope | Effect |
|-------|--------|
| `*` | Bypasses all permission checks |
| `posts.*` | Matches any key with the `posts.` prefix (e.g. `posts.create`, `posts.update`) |
| `posts.create` | Matches only the exact key |

## Permission Nodes

Each grant is a row in `permission_nodes`:

| Field | Description |
|-------|-------------|
| `actor` | `user:<id>` or `group:default` |
| `key` | Permission key string |
| `type` | Grant type |
| `value` | JSONB (boolean `true` for simple grants) |
| `group_id` | Optional permission group reference |
| `expired_at` | Optional TTL |
| `affected_at` | Optional activation time |

## Permission Groups

`PermissionGroupEntity` + `PermissionGroupMemberEntity` let you assign a set of permissions to multiple actors at once. The `default` group is seeded on first migration and grants all registered permission keys to every member.

## Punishment-Based Blocking

A punishment with the permission-modification type can block specific permission keys for an actor. Blocked permissions take precedence over granted nodes, including group memberships.

## Well-Known Endpoint

```
GET /.well-known/permissions
```

Returns all registered permission keys. Public, no auth required.

```json
{
  "count": 282,
  "permissions": [
    { "key": "accounts.connections.view", "name": "AccountsConnectionsView" },
    { "key": "accounts.delete", "name": "AccountsDeletion" }
  ]
}
```
