---
title: Solink
description: Track music, anime, books, games and video on Solar Network
---

# Solink

**Solink** is Solar Network's media tracking feature. It keeps a record of what you are listening to and watching, mirrors your Bangumi and Steam libraries, and shares reviews and collections with your friends.

The feature is powered by the **Pulsar** service.

## Opening Solink

Open **Account → Solink** in Solian. The page is organized into:

| Section | What it shows |
|---------|---------------|
| Now playing | What you are playing right now |
| Media stats | Listening and watching totals |
| Collections | Your shelves and playlists |
| Reviews | Works you reviewed or rated |
| Bangumi sync | Linked Bangumi account and mirrored collections |
| Rewind | Your year in review |

## Now playing

When GroovyBox or another supported player is running, your current track appears on your profile and to friends who follow your activity. Playback sessions can be paused or ended from the account settings.

Presence is scoped to your account, so you can turn activity sharing off in your account privacy settings without disconnecting the player.

## Bangumi sync

Solink can mirror your Bangumi collections in both directions:

1. Link Bangumi under **Account → Connections**.
2. Return to **Account → Solink → Bangumi sync**.
3. Choose the conflict policy used when both sides changed:
   - **Bangumi wins** — the Bangumi copy overwrites Solink.
   - **Solink wins** — the Solink copy overwrites Bangumi.
   - **Newest wins** — whichever was edited most recently.
4. Enable **Background sync** or press **Sync now**.

Anime, books, games and live-action collections all sync, including status, rating and notes. Unlinking stops future syncs but keeps the collections already mirrored in Solink.

If the server has not configured Bangumi linking, the section shows a notice instead of the link button.

## Reviews, collections and rewind

- **Reviews** let you rate a work and leave a short review; changes are published to your profile timeline.
- **Collections** are shared shelves of works you want to recommend. You can keep some public and some private.
- **Rewind** generates a yearly recap of your listening and watching, which you can keep private or share.

## Where it shows up

Solink activity is part of the social feed: reviews, status changes and now-playing can appear as service events in the Explore timeline and on your profile, depending on your privacy settings.

## Privacy

| Data | Who can see it by default |
|------|---------------------------|
| Now playing | Friends, depending on presence settings |
| Listening history | You; public if you enable it |
| Collections | Visibility is per collection |
| Reviews | Public on your profile |
| Rewind | Private until you share it |

You can adjust activity sharing under **Account → Settings → Presence**, and collection visibility from the Solink page.
