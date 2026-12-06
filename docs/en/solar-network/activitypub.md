---
title: ActivityPub
description: "Starting from the DysonNetwork era, Solar Network's server software has provided ActivityPub support. The current LightHouse backend keeps the federation sur…"
---

# ActivityPub

Solar Network's server software has supported ActivityPub since the DysonNetwork era. The current LightHouse backend still provides it and is labelled **Beta** in the client.

This means you can use Solar Network as part of the Fediverse and interact with Mastodon and other instances.

## Actor

The ActivityPub protocol is built upon Actors. On Solar Network, the Actor is not the user, but the **Publisher**. 
For user-level actions such as reacting to posts, the server looks for the first Publisher the user created and checks whether that Publisher has an Actor enabled.

Solar Network's ActivityPub feature has to be activated manually. Go to the Creator Center, select the Publisher you want to enable, and activate its Actor to join the Fediverse.

## Supported Scope

Currently, Solar Network supports the following Activities:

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

Solar Network can also display local post attachments on the Fediverse, and show posts and attachments from the Fediverse (a suitable network connection is required).

Solar Network does not support Mastodon's Content Warning or Polls, and it will not deliver polls or other unsupported embeds to the Fediverse.

Solar Network posts store rich text as Markdown, while ActivityPub typically uses HTML. The client converts HTML to Markdown for rendering, and the server converts it back to HTML before delivering it to the ActivityPub Inbox. As a result, some special syntax such as spoilers and highlights does not work on the Fediverse.

Solar Network does not currently support Follower management and accepts Follow requests automatically.

## Boxes

ActivityPub's Inbox and Outbox count against Solar Network's global Rate Limiting (120 reqs/min). Keep this in mind when building third-party software that interacts with Solar Network's ActivityPub.

Solar Network does not store Activities, so all Activities are built on the fly. As a result, the delivered ActivityId and the Id provided in the Outbox usually differ. Use the Object URI to identify an object.
