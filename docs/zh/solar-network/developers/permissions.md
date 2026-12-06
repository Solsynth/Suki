---
title: 权限系统
description: "Solar Network 使用细粒度的属性权限模型。需要修改数据的接口会声明所需权限键，Stargate 会在允许请求前检查操作者的权限节点。"
---

# 权限系统

Solar Network 使用细粒度的属性权限模型。需要修改数据的接口会声明所需权限键，Stargate 会在允许请求前检查操作者的权限节点。

## 架构

```
客户端请求
  → Bearer/Cookie/查询参数认证（Stargate DyAuthService）
  → 权限检查（OAuth scope 门禁、超级用户绕过、权限节点查询）
  → 服务处理器
```

只有 Stargate 负责校验令牌并维护权限图。其他 LightHouse 服务通过 mTLS gRPC 调用 Stargate，因此每个服务执行的规则都一致。

## 权限键

约定：`{域}.{资源}.{动作}`

示例：

- `posts.create`
- `chat.messages.delete`
- `wallets.balance.modify`

### 完整列表

权威列表以 `GET /.well-known/permissions` 的实时清单为准。当前部署包含 282 个权限键：

| 域 | 权限键 |
|----|--------|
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

## OAuth Scope 过滤

当请求来自 OAuth 会话时，令牌的 scope 会与所需权限键进行匹配：

| Scope | 效果 |
|-------|------|
| `*` | 绕过所有权限检查 |
| `posts.*` | 匹配任何以 `posts.` 开头的键（如 `posts.create`、`posts.update`） |
| `posts.create` | 仅匹配完全相同的键 |

## 权限节点

每条授权是 `permission_nodes` 表中的一行：

| 字段 | 说明 |
|------|------|
| `actor` | `user:<id>` 或 `group:default` |
| `key` | 权限键字符串 |
| `type` | 授权类型 |
| `value` | JSONB（简单授权为布尔值 `true`） |
| `group_id` | 可选的权限组引用 |
| `expired_at` | 可选过期时间 |
| `affected_at` | 可选生效时间 |

## 权限组

`PermissionGroupEntity` + `PermissionGroupMemberEntity` 允许将一组权限一次性授予多个操作者。首次迁移会创建 `default` 组，并向所有成员授予所有已注册权限键。

## 基于处罚的屏蔽

带有权限修改类型的处罚可以为操作者屏蔽特定权限键。被屏蔽的权限优先于已授予的节点，包括通过权限组获得的权限。

## Well-Known 接口

```
GET /.well-known/permissions
```

返回所有已注册的权限键，公开且无需认证。

```json
{
  "count": 282,
  "permissions": [
    { "key": "accounts.connections.view", "name": "AccountsConnectionsView" },
    { "key": "accounts.delete", "name": "AccountsDeletion" }
  ]
}
```
