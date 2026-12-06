---
title: 端到端加密（MLS）
description: Solar Network 的加密聊天如何运作
---

# 端到端加密（MLS）

Solar Network 使用 **MLS**（Messaging Layer Security）加密聊天，客户端基于 OpenMLS 实现。服务器永远看不到明文：它只存储加密载荷，并在设备之间转发 MLS 信封。

## 组成

| 组成 | 位置 | 作用 |
|------|------|------|
| 密钥包 | Stargate `/e2ee/mls/devices/me/kps` | 每台设备一个，供其他成员将你加入群组 |
| 群组状态 | Stargate `/e2ee/mls/groups/:groupId/...` | 维护 Commit、Epoch 与群组信息 |
| 信封 | Stargate `/e2ee/mls/envelopes/...` | 按设备投递 MLS 握手/Welcome 消息 |
| 聊天室加密模式 | Messager `/chat/:id/mls/enable` | 将聊天室标记为 MLS 加密 |
| 加密消息 | Messager `/chat/:id/messages` | 密文以及 `encryption_meta` |

## 启用加密聊天室

```
POST /messager/chat/{roomId}/mls/enable
```

响应会返回要使用的 MLS 群组 ID。调用者必须是聊天室所有者，且拥有支持 MLS 的设备。

## 设备生命周期

1. 启动时发布密钥包：

```
PUT /stargate/e2ee/mls/devices/me/kps
```

2. 添加成员前，确认该账号有可用设备：

```
GET /stargate/e2ee/mls/users/{accountId}/ready
```

3. 用初始成员集合创建群组，并向他们的设备分发 Welcome 消息：

```
POST /stargate/e2ee/mls/groups/{groupId}/bootstrap
POST /stargate/e2ee/mls/groups/{groupId}/welcome/fanout
```

4. 成员变化时提交变更并再次分发：

```
POST /stargate/e2ee/mls/groups/{groupId}/commit
POST /stargate/e2ee/mls/groups/{groupId}/commit/fanout
```

## 发送与接收

发送带密文和元数据的消息：

```json
{
  "content": "<密文>",
  "encryption_meta": {
    "scheme": "chat.mls.v2",
    "epoch": 7
  }
}
```

Messager 会执行以下规则：

- E2EE 聊天室拒绝明文（`chat.e2ee_payload_required`）。
- MLS 聊天室要求 scheme 为 `chat.mls.v2` 且 epoch 匹配（`chat.mls_payload_required`、`CHAT_E2EE_MLS_EPOCH_MISMATCH`）。
- 群组尚未创建时会返回 `chat.e2ee_mls_group_not_ready`。

落后的设备拉取待处理信封：

```
GET  /stargate/e2ee/mls/envelopes/pending
POST /stargate/e2ee/mls/envelopes/{envelopeId}/ack
```

## 实时事件

| 事件 | 含义 |
|------|------|
| `system.mls.epoch_changed` | 聊天室群组 epoch 已推进，需要刷新群组状态 |
| `chat.mls_payload_required` | 消息因缺少有效 MLS 载荷被拒绝 |
| `messages.placeholder.expired` | 无法解密消息的占位内容已过期 |
| `e2ee.kp.depleted` | 当前设备密钥包不足，需要上传更多 |
| `e2ee.group.reset` | 群组已重置，需要重新创建 |

## 恢复与限制

- **吊销设备**（`POST /stargate/e2ee/mls/devices/:deviceId/revoke`）需要交互式会话并提升为 sudo。
- **重置群组**（`POST /stargate/e2ee/mls/groups/:groupId/reset`）会轮换群组，成员需要重新加入。
- 对于没有群组状态的客户端，MLS 聊天室会显示本地化占位文本（包括推送通知），而不是原始密文。
- 当前 MLS 版本不加密语音消息（`CHAT_E2EE_VOICE_NOT_SUPPORTED_V1`），且不支持从 E2EE 消息转发。
