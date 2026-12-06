---
title: Blade 网关 API
description: 服务路由、WebSocket 网关、健康检查与中继发现
outline: false
---

# Blade 网关 API

**Blade** 是边缘网关，负责转发 HTTP、处理 WebSocket、监控服务健康状态并发布 L4 中继目录。它本身不是功能服务，没有账号接口。

基础地址：`https://api.solian.app`

## 网关接口

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/.well-known/routes` | 机器可读的路由表 |
| `GET` | `/health` | 网关健康状态 |
| `GET` | `/health/:service` | 单个服务的健康状态 |
| `GET` | `/relays` | 公开中继目录（客户端选择最近的中继） |
| `GET` | `/config/site` | 公开站点配置 |
| `GET` | `/meta` | 网关元数据 |
| `GET` | `/ws` | WebSocket 网关（见下） |

服务接口以 `/<服务名>/<路径>` 转发，完整规则见[路由与网关](../developers/routing.md)。

## WebSocket

```
wss://api.solian.app/ws?namespace=dev.solsynth.solian&tk=<access-token>
```

- `namespace` 按产品隔离连接注册表和在线状态。Solian 使用 `dev.solsynth.solian`。
- 认证接受常用的 `Authorization` 请求头、`AuthToken` Cookie，或供浏览器和原生 WebSocket 客户端使用的 `?tk=`。
- 网关会发送心跳 ping，长时间没有心跳的连接会过期。
- 支持确认机制的客户端可以在连接时发送 `session.resume`，并对携带 `_ack_id` 的帧发送 `session.ack`，从而让 `messages.*` 获得至少一次投递。

数据包格式、事件类型与确认协议详见[路由与网关](../developers/routing.md)和[聊天](../developers/chat.md)。

## 服务发现

Blade 将静态服务表与通过 gRPC `DyServiceDiscoveryService` 上报的实时注册合并。已注册实例优先于配置地址，健康检查通过 Redis 在所有网关副本间共享。运维细节请参阅 LightHouse 仓库中的 `internal/blade/docs/SERVICE_REGISTRY.md`。

## L4 中继

中继节点部署在集群之外，通过网关控制面注册。`GET /relays` 是公开接口，返回每个中继的主机、端口、地区、权重与健康状态；客户端按延迟排序并连接最优中继。TLS 端到端透传，中继不会终止 TLS。
