---
title: Solar Network 推送
description: Solar Network 的原生推送通知系统
---

# Solar Network 推送

Solar Network Push（也称为 **SOP**，即 Solar Open Push，由 **Metoer** 服务提供）是平台原生的通知推送系统。与第三方推送服务（APNs、FCM）不同，Solar Network Push 不需要外部推送令牌，直接与你的认证会话配合工作。

## 接口

| 用途 | 接口 |
|------|------|
| 注册推送令牌 | `POST /ring/notifications/sop/subscription` |
| 按令牌列出通知 | `GET /ring/notifications/sop` |
| 实时 SSE 流 | `GET /ring/notifications/sop/stream` |

`ring` 是 Metoer 的网关别名，使用 `metoer` 也可以。

## Solar Network Push 工作原理

1. **认证**：使用你的常规 Solar Network 会话
2. **注册**：将 Solar Network Push 注册到你的设备/会话
3. **获取**：获取通知历史，完成初始同步
4. **推送**：通过 SSE（服务器推送事件）实时流式推送通知
5. **重连**：断开后重新同步

## 为什么使用 Solar Network Push

- 不需要第三方推送令牌
- 任何支持 HTTP 客户端的平台都能使用
- 通知历史按账户隔离
- 通过 SSE 流实时推送

## 关键行为

- Solar Network Push 具有设备感知去重功能：如果 Solar Network Push 处于活动状态，其他实时路径可能不会重复推送事件
- 可以用列表 API 补取遗漏的通知
- SSE 是实时更新通道
- 断开后始终重新连接并重新同步
