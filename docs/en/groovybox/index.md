---
title: GroovyBox
description: A cross-platform music player for your servers, streaming services and local library
---

# GroovyBox

**GroovyBox** is the Solar Network music player. It unifies OpenSubsonic servers, Jellyfin, Apple Music, NetEase Cloud Music, YouTube Music and local files into one on-device library, and connects that library to Solink (Pulsar).

[How GroovyBox works](./architecture.md) covers the internals, and [Writing plugins](./plugins.md) covers JavaScript library providers.

## Library sources

Open **Connect a library** and pick a provider:

| Source | What you need |
|--------|---------------|
| OpenSubsonic (Navidrome, Gonic, Airsonic, Jellyfin) | Server address, username and password (salted token auth) |
| Jellyfin | Native sign-in |
| Apple Music | System MusicKit authorization; personal mixes, recently played, radio and stations, plus custom endless stations. Requires an active Apple Music subscription; on Android, install and sign in to Apple Music first |
| NetEase Cloud Music | A self-hosted `NeteaseCloudMusicApiEnhanced` bridge URL and QR sign-in, with daily mixes and red-heart favourites |
| YouTube Music | Guest mode or a signed-in cookie/WebView |
| Local files | Create a Local Files library in a folder you pick (or app storage), then add songs; tags, covers and lyrics are extracted automatically |
| Plugins | Install a folder with `manifest.json` + `main.js` |

The unified library keeps one canonical track per song and links every source copy to it, so lyrics, favourites and play history survive adding or removing a server. Device playlists, server playlists and Solink playlists are merged into a single list.

## Playback

- Play/pause, seek, shuffle, repeat off/queue/single, and a persistent visible queue.
- **Seamless playback** with the next track preloaded; optional fixed gap.
- **Equal-power crossfade** up to 12 seconds.
- **Loudness normalization** at −16 LUFS for streamed tracks.
- **10-band equalizer** with presets, plus left/right balance.
- **Sleep timer** with a gentle fade-out.
- **Infinite playback** appends similar tracks when the queue ends.
- **Preferred library** and cross-library fallback when a copy is unavailable.
- **Other versions** switches the current queue slot to another library's copy.
- Media session controls for lock screen, notifications, headset buttons and keyboard shortcuts.

Apple Music plays through the system MusicKit player; the app's own media session stands down while MusicKit owns playback.

## Lyrics

- Timed lyrics with Apple Music-style karaoke sweep and tap-to-seek.
- Multiple sources ranked by weight and match confidence: NetEase, LRCLIB, Apple Music, the library and embedded tags.
- **Pronunciation** (Romaji, Pinyin, Hangul romanization) and line-by-line **translation** through the signed-in Pulsar server.
- **Find lyrics** searches LRCLIB, imports `.lrc` files and browses Pulsar contributions.
- **Edit lyrics** supports timing mode, text/LRC mode, offset nudging and **Share to Pulsar**.

## Explore, search and offline

- **Explore** shelves include Smart shuffle, Made for you, Friends are listening, Recently added, provider shelves such as NetEase daily recommendations and charts, and Apple Music discovery with personal mixes, recently played and radio stations. You can reorder or collapse shelves and pin playlists on the dashboard.
- **Smart shuffle** builds a mix from favourites, history and libraries, grouped by genre and mood and spaced by artist.
- **Favourites** appear at the top of the library: device favourites across connected sources, plus account-wide **Liked on Solink** albums and playlists. Solink favourites sync across devices and can be imported from connected providers.
- **Search** has two tabs: **Library** (only what your sources hold) and **Explore** (store catalog).
- **Listening stats** stay on the device and count plays, time listened, most played tracks and artists, and recently played songs.
- **Downloads** queue tracks, albums, playlists or whole libraries for offline playback; offline mode swaps Explore for your downloaded collection and queues scrobbles until the network returns.

## Solink integration

Sign in with Solarpass from **Settings → Solink** (browser PKCE or device code). Once signed in:

| Feature | What it does |
|---------|--------------|
| Presence scrobbling | Publishes now-playing and completed plays to Pulsar (offline queue supported) |
| Library Sync | Syncs tracks, links, lyrics, plays and settings across devices; sources and passwords never leave the device |
| Solink favourites | Account-wide hearts, importable from connected providers |
| Solink playlists | Create, rename and sync playlists to the cloud |
| Share | Public links at `mu.solian.app/m/<id>` |
| Your taste | Pulsar listening statistics on your profile |
| Friends are listening | Friends' live presence |
| Lyrics translation | Uses the account's Pulsar server |

Self-hosters can change the **Server URL** and **OAuth Client ID** under **Server settings**. Disconnecting clears the session and queued scrobbles.

## Plugins

GroovyBox can load JavaScript library providers. A plugin is a folder with `manifest.json` and `main.js`; each installed provider becomes a connectable library. Plugins run sandboxed with host-mediated HTTP, MD5 and logging. Example providers (Kugou, Kuwo, Bilibili) live in the repository and are not bundled with the app.

See [Writing plugins](./plugins.md) for the manifest, sandbox contract, sign-in and packaging.

## Settings and data

- Appearance: theme (system, light or dark), dynamic color and language. Dynamic color takes its seed from the playing cover; when it is off or the track has no usable cover, the app's light-gray brand seed is used.
- Tone and transitions: seamless playback, crossfade, balance, loudness, equalizer.
- Library: import files, refresh everything, stored lyrics.
- Data: export/import a backup, export the SQLite database.
- Updates: launch checks, release channel and manual check through Solsynth Express.

## Platforms

Windows, Linux and Android builds are published through Express. iOS and macOS are supported (macOS 14+ for Apple Music playback), and the desktop app includes a separate always-on-top mini player window. The web build is not a supported target.
