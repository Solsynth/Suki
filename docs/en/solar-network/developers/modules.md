---
title: Modules and Feature Flags
description: How LightHouse mounts and unmounts features per deployment
---

# Modules and Feature Flags

Every LightHouse service is assembled from **modules**. A module is a compile-time registry entry that declares its ID, whether it is enabled by default, the ports it needs and provides, and the HTTP routes it mounts. Deployments can disable modules they do not want, and clients can discover the resolved set at runtime.

## Module IDs

IDs are reverse-DNS:

```
app.solian.sphere.posts
app.solian.messager.chat
app.solian.pulsar.bangumi
app.solian.id.wallet
app.solian.e2ee
```

The prefix identifies the service, and the tail names the feature. Some modules are `feature` modules (user-facing behaviour) and some are `integration` modules (adapters such as payment providers or notification channels).

## Configuration

Each service has a `[modules]` section in its config:

```toml
[modules]
enabled  = ["app.solian.sphere.posts", "app.solian.sphere.publishers"]
disabled = ["app.solian.sphere.livestreams"]
```

- `disabled` always wins over `enabled`.
- A module with `DefaultEnabled = true` is on unless disabled.
- Dependencies declared with `Requires` are validated at startup; a missing dependency aborts the service with a clear error.

## Runtime discovery

Every service exposes the resolved module set:

```
GET /api/modules
```

```json
{
  "service": "sphere",
  "modules": [
    {
      "id": "app.solian.sphere.posts",
      "kind": "feature",
      "enabled": true,
      "required": false,
      "capabilities": ["posts.read", "posts.create", "posts.moderate"]
    }
  ],
  "capabilities": ["posts.read", "posts.create", "posts.moderate"]
}
```

Use this instead of hardcoding feature availability: a deployment may run without livestreams, surveys or Bangumi sync.

## Ports

Modules communicate through **ports** — named interfaces such as `integrations.accounts`, `integrations.files`, `integrations.realtime`, `integrations.notify`, `integrations.payments`, `integrations.subscriptions` and `integrations.domains`. One module provides a port implementation; other modules consume it. This is how, for example, Sphere settles an award through the wallet without importing Stargate's wallet package.

When a port is not provided, the consuming feature is disabled or degrades gracefully, depending on the module contract.

## What this means for clients

- Do not assume a feature exists on every instance. Check `/api/modules`.
- A 404 from a feature route may mean the module is disabled, not that the route is gone.
- The contracts for the Go fleet live in `docs/MODULE_CONTRACT.md` in the LightHouse repository; DysonFS also documents its own module system.
