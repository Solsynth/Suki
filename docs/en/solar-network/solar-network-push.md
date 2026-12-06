---
title: Solar Network Push
description: Solar Network's native push notification system
---

# Solar Network Push

Solar Network Push (also called **SOP**, Solar Open Push, and served by the **Metoer** service) is the platform's native notification delivery system. Unlike third-party push services (APNs, FCM), Solar Network Push doesn't require external push tokens — it works directly with your authenticated session.

## Endpoints

| Purpose | Endpoint |
|---------|----------|
| Register a push token | `POST /ring/notifications/sop/subscription` |
| List notifications by token | `GET /ring/notifications/sop` |
| Live SSE stream | `GET /ring/notifications/sop/stream` |

`ring` is the gateway alias for Metoer; `metoer` works too.

## How Solar Network Push Works

1. **Authenticate** with your normal Solar Network session
2. **Register** Solar Network Push for your device/session
3. **Fetch** notification history for initial sync
4. **Stream** real-time notifications via SSE (Server-Sent Events)
5. **Re-sync** on disconnect

## Why Use Solar Network Push

- No third-party push token required
- Works on any platform with an HTTP client
- Account-scoped notification listing as source of truth
- Real-time delivery via SSE stream

## Key Behaviors

- Solar Network Push has device-aware deduplication — if Solar Network Push is active, other real-time paths may not duplicate events
- The list API is the source of truth for missed notifications
- SSE is the live-update channel
- Always reconnect and re-sync after disconnection
