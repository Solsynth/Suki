---
title: 模块与功能开关
description: LightHouse 如何按部署挂载或卸载功能
---

# 模块与功能开关

每个 LightHouse 服务都由**模块**组装而成。模块是编译期注册表中的一个条目，声明自己的 ID、是否默认启用、需要和提供哪些端口，以及会挂载哪些 HTTP 路由。部署可以关掉不需要的模块，客户端可以在运行时查询最终生效的模块集合。

## 模块 ID

ID 采用反向域名格式：

```
app.solian.sphere.posts
app.solian.messager.chat
app.solian.pulsar.bangumi
app.solian.id.wallet
app.solian.e2ee
```

前缀标识服务，后半部分标识功能。部分模块是 `feature`（面向用户的行为），部分是 `integration`（支付渠道、通知渠道等适配器）。

## 配置

每个服务的配置中有一个 `[modules]` 段：

```toml
[modules]
enabled  = ["app.solian.sphere.posts", "app.solian.sphere.publishers"]
disabled = ["app.solian.sphere.livestreams"]
```

- `disabled` 的优先级始终高于 `enabled`。
- `DefaultEnabled = true` 的模块默认开启，除非被禁用。
- 通过 `Requires` 声明的依赖会在启动时校验；缺少依赖会让服务带着明确错误退出。

## 运行时发现

每个服务都会暴露最终生效的模块集合：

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

请用它判断功能是否可用，而不是硬编码：某个部署可能没有直播、问卷或 Bangumi 同步。

## 端口

模块之间通过**端口**通信——端口是命名接口，例如 `integrations.accounts`、`integrations.files`、`integrations.realtime`、`integrations.notify`、`integrations.payments`、`integrations.subscriptions`、`integrations.domains`。一个模块提供端口实现，其他模块消费它。例如 Sphere 通过钱包结算打赏时，无需直接导入 Stargate 的钱包包。

当端口没有提供方时，消费方会按模块契约禁用相关功能或优雅降级。

## 对客户端意味着什么

- 不要假设每个实例都有某个功能，请检查 `/api/modules`。
- 功能路由返回 404 可能表示模块被禁用，而不是路由消失。
- Go 服务群的模块契约见 LightHouse 仓库的 `docs/MODULE_CONTRACT.md`；DysonFS 还有自己的模块系统文档。
