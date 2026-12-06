---
title: Stargate API
description: Accounts, authentication, wallet, realms, check-in, progression and identity services
outline: false
---

# Stargate API

**Stargate** is the identity and account service. It consolidates what used to be split across Passport, Padlock and Wallet on the old DysonNetwork stack.

Gateway prefix: `https://api.solian.app/stargate`

Authentication: `Authorization: Bearer <token>` (also accepts the `AuthToken` cookie or `?tk=` for websocket/browser cases, see [Routing](../developers/routing.md)).

## Authentication

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/auth/challenge` | Start a login challenge with an identifier and factor |
| `GET` | `/auth/challenge/:id` | Inspect a pending challenge |
| `GET` | `/auth/challenge/:id/factors` | List factors available for the challenge |
| `POST` | `/auth/challenge/:id/factors/:factorId` | Request a code for a factor (e.g. send an email OTP) |
| `PATCH` | `/auth/challenge/:id` | Submit the challenge response and finish login |
| `POST` | `/auth/challenge/:id/approve` / `decline` | Approve or reject a login from another device |
| `POST` | `/auth/passkey/start` | Begin a WebAuthn assertion |
| `POST` | `/auth/passkey/:id/complete` | Complete a passkey login |
| `POST` | `/auth/token` | Exchange a challenge or refresh token for tokens |
| `POST` | `/auth/refresh` | Refresh an access token |
| `POST` | `/auth/logout` | Revoke the current session |
| `POST` | `/auth/sudo` | Elevate the session for sensitive operations |
| `POST` | `/auth/handoff/token` | Redeem a cross-domain hand-off code |
| `POST` | `/auth/qr/generate` | Create a QR login code |
| `GET` | `/auth/qr/:id` | Poll a QR login code |
| `POST` | `/auth/qr/:id/scan` / `approve` / `decline` | Handle a QR login from a signed-in device |
| `GET` | `/auth/captcha` | Get captcha configuration |
| `POST` | `/auth/captcha` | Verify a captcha response |
| `POST` | `/auth/recover` | Recover an account with a recovery code |

## OIDC provider

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/auth/open/authorize` | Authorization endpoint used by `id.solian.app` |
| `POST` | `/auth/open/token` | Token endpoint |
| `GET` | `/auth/open/userinfo` | UserInfo endpoint |
| `POST` | `/auth/open/device/code` | Device authorization grant |
| `GET` | `/auth/open/device/:userCode` | Inspect a device code |
| `POST` | `/auth/open/device/:userCode/approve` / `decline` | Approve or deny a device |

Third-party login providers (Google, Apple, Microsoft, Steam, Discord, GitHub, Afdian, Twitter, Last.fm, Bangumi) live under `/auth/providers`, `/auth/login/:provider` and `/auth/callback/:provider`.

## Accounts and profiles

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`PATCH`/`DELETE` | `/accounts/me` | Read, update or delete the current account |
| `GET`/`PATCH` | `/accounts/me/profile` | Current account profile |
| `GET` | `/accounts/:name` | Public profile by name |
| `GET` | `/accounts/id/:id` | Public profile by ID |
| `GET` | `/accounts/search` | Search accounts |
| `GET` | `/accounts/:name/followers` / `following` | Social graph |
| `GET`/`POST`/`DELETE` | `/relationships...` | Friends, follows, blocks, mutes, close friends, requests |
| `GET` | `/accounts/me/statuses` | Online status and presence activities |

## Security

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/factors` | List or add authentication factors |
| `POST` | `/factors/password`, `/factors/passkey` | Add a password or passkey factor |
| `POST` | `/factors/:id/enable` / `disable` | Toggle a factor |
| `GET` | `/sessions` | List active sessions |
| `DELETE` | `/sessions/:id` | Revoke a session |
| `GET` | `/devices` | List known devices |
| `GET`/`POST` | `/contacts` | Contact addresses used for verification |
| `GET` | `/authorized-apps`, `/api-keys` | OAuth apps and personal API keys |

## Wallet and billing

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/wallets` | List or create wallets |
| `GET` | `/wallets/balance` | Current balances |
| `GET` | `/wallets/transactions` | Transaction history |
| `POST` | `/wallets/exchange` | Exchange between currencies (`points`, `golds`) |
| `POST` | `/wallets/transfer` | Transfer between wallets |
| `GET`/`POST` | `/wallets/funds` | Crowdfunds |
| `GET`/`POST` | `/orders` | Orders and payment status |
| `GET`/`POST` | `/subscriptions` | Subscription catalog, activation and cancellation |
| `GET`/`POST` | `/subscriptions/gifts` | Purchase, send and redeem gift subscriptions |
| `GET` | `/wallet-products/catalog` | Purchasable products |

## Realms

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/realms` | List or create realms |
| `GET`/`PATCH`/`DELETE` | `/realms/:slug` | Realm details |
| `GET`/`POST` | `/realms/:slug/members` | Membership |
| `GET`/`POST` | `/realms/:slug/boosts` | Boosts and leaderboard |
| `GET`/`POST` | `/realms/:slug/permissions/roles` | Role permissions |
| `GET` | `/realms/:slug/posts/moderation-logs` | Moderation history |

## Check-in, calendar and progression

| Method | Path | Description |
|--------|------|-------------|
| `GET`/`POST` | `/accounts/me/check-in` | Read today's check-in or check in |
| `GET`/`POST` | `/accounts/me/calendar/events` | Calendar events |
| `GET` | `/accounts/me/calendar/merged` | Merged calendar |
| `GET` | `/notable-days` | Public special days |
| `GET` | `/fortune`, `/fortune/random` | Daily fortune |
| `GET` | `/accounts/me/progression/achievements` | Achievements and stats |
| `GET` | `/accounts/me/progression/quests` | Quests |
| `GET` | `/accounts/me/badges`, `/leveling`, `/credits` | Badges, leveling and social credit |

## Passes, tickets and NFC

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/accounts/me/passbook/member` | Apple Wallet member pass |
| `GET`/`POST` | `/passkit/v1/...` | Apple Wallet web-service protocol |
| `GET`/`POST` | `/tickets` | Support tickets and messages |
| `GET`/`POST`/`DELETE` | `/nfc` | NFC tags and physical passports |
| `GET` | `/accounts/me/punishments` | Punishment history |

## E2EE / MLS

| Method | Path | Description |
|--------|------|-------------|
| `PUT` | `/e2ee/mls/devices/me/kps` | Publish this device's key package |
| `GET` | `/e2ee/mls/kp/status` | Key package status |
| `GET` | `/e2ee/mls/users/:accountId/ready` | Check whether a user has a usable device |
| `POST` | `/e2ee/mls/groups/:groupId/bootstrap` | Create an MLS group |
| `POST` | `/e2ee/mls/groups/:groupId/commit` | Commit a group change |
| `POST` | `/e2ee/mls/groups/:groupId/welcome/fanout` | Fan out Welcome messages |
| `POST` | `/e2ee/mls/messages/fanout` | Fan out an encrypted message |
| `GET` | `/e2ee/mls/envelopes/pending` | Pending envelopes for this device |
| `POST` | `/e2ee/mls/envelopes/:envelopeId/ack` | Acknowledge an envelope |
| `POST` | `/e2ee/mls/devices/:deviceId/revoke` | Revoke a device (requires sudo) |
| `POST` | `/e2ee/mls/groups/:groupId/reset` | Reset a group |
