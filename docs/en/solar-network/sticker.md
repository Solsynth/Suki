---
title: Stickers & Sticker Packs
description: Learn about the sticker system on Solar Network
---

# Stickers & Sticker Packs

Stickers are custom emojis on Solar Network.
You can upload images to create emojis, which can be used in almost all places that support Markdown rich text.

## Creation

Stickers belong to Sticker Packs, and Sticker Packs belong to Publishers, so you need a Publisher to create stickers.
See the "Publishers" section to learn more.

Sticker Packs support custom icons. If no icon is specified, the first sticker in the pack will be used as the Sticker Pack's icon.

## Rendering Logic

Stickers resize depending on context. If a block of text contains only a single sticker, it renders enlarged; otherwise it uses the normal size.

- Enlarged: `80x80`
- Normal: `20x20`

Upload images of at least `80x80` pixels so they display clearly.

## Usage

In the Solian App, the chat box provides an expandable panel on the left, which helps you select and insert stickers into your messages.
For other places, you can use stickers by manually typing the sticker placeholder. The format is `:prefix+slug:`.
Here, `prefix` is the Sticker Pack prefix, and `slug` is the alias set when the sticker was created.

In most input fields, typing the first colon and waiting a moment triggers autocomplete for the sticker placeholder.

Stickers from all Sticker Packs will appear in autocomplete regardless of subscription status, while only subscribed Sticker Packs will be displayed in the sticker picker.
However, subscription status does not affect whether a sticker is rendered or not.
