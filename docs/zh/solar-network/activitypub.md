---
title: ActivityPub
description: "自 DysonNetwork 时代起，Solar Network 的服务端软件就开始提供 ActivityPub 支持。当前的 LightHouse 后端保留了联邦能力，在客户端中标记为 Beta。"
---

# ActivityPub

自 DysonNetwork 时代起，Solar Network 的服务端软件就开始提供 ActivityPub 支持。
当前的 LightHouse 后端保留了联邦能力，在客户端中标记为 **Beta**。

这意味着你可以把 Solar Network 当作联邦社交网络的一员，和 Mastodon 以及其他软件的实例互动。

## Actor

ActivityPub 协议建立在 Actor 的基础上。而 Solar Network 的 Actor 不是指用户，而是指发布者。
反应帖子这类用户级操作，我们会找到用户创建的第一个发布者，再查询该发布者是否创建了 Actor。

Solar Network 的 ActivityPub 功能需要手动启用。前往创作者中心，选择想要启用的发布者，
启用对应的 Actor 即可加入联邦网络。

## 支持范围

目前 Solar Network 实现了对以下 Activity 的支持：

- Create
- Update
- Delete
- Follow
- Like
- Accept
    - Follow
- Undo
    - Follow
    - Like

Solar Network 支持把本地帖子的附件显示在联邦网络上，
也支持显示联邦网络上的帖子和附件（需要有适合的网络）。

不过 Solar Network 不支持 Mastodon 的 Content Warning 和投票，
也不会把投票等其他 Embed 投递到联邦网络。

Solar Network 的帖子用 Markdown 格式存储富文本，而 ActivityPub 通常使用 HTML，
所以客户端会把 HTML 转换为 Markdown 来渲染，服务器也会转换为 HTML 再投递到 ActivityPub 的 Inbox。
因此部分特殊语法（如隐藏、高亮）也就无法在联邦网络上使用。

Solar Network 目前不支持 Follower 管理，会采用自动接受的策略。

## Boxes

ActivityPub 的 Inbox 和 Outbox 同样受 Solar Network 全局的 Rate Limiting (120 reqs/min) 限制。
在构建对接 Solar Network 的 ActivityPub 第三方软件时，请注意这一点。

另外，Solar Network 不存储 Activity，所有 Activity 都是动态构建的。
因此投递的 ActivityId 和 Outbox 提供的 Id 很可能不相同。建议使用 Object URI 来表示。
