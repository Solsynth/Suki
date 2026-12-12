---
title: Writing plugins
description: Build a JavaScript library provider for GroovyBox, from the manifest and sandbox contract to sign-in, localisation and packaging
---

# Writing plugins

GroovyBox can load library providers written in JavaScript. A plugin is a folder with a `manifest.json` and a `main.js`; every provider the manifest declares becomes a connectable library beside the built-in sources. Plugins run in a sandbox: they describe requests, and the host performs them. The runtime is QuickJS on Android, Windows and Linux and JavaScriptCore on iOS and macOS.

None of the example plugins ship with the app. A service that changes its API breaks that plugin; other libraries keep working.

## What a plugin is

A plugin folder looks like this:

```
myprovider/
  manifest.json
  main.js
  icon.svg
  i18n/
    en-US.json
    zh-CN.json
```

`manifest.json` and `main.js` are required. The icon and translation files are optional. The app copies an installed plugin to `{appSupport}/plugins/<plugin id>` and loads it from there.

Install plugins from **Settings → Plugins**:

| Action | Where it is offered |
|--------|---------------------|
| **Install from folder** | Desktop platforms with a real filesystem path |
| **Install from ZIP** | Every platform, including Android and iOS |
| **Browse marketplace** | Every platform with a network connection |
| **Reload** | After replacing a plugin's files on disk |

The repository ships five reference providers: `kugou/`, `kuwo/`, `bilibili/`, `netease/` and `ytmusic/`. They show multi-step HTTP chains, request signing, QR and WebView sign-in, and lyrics lookup.

## Quick start

A minimal provider needs a manifest and two or three functions.

```json
{
  "id": "dev.example.myprovider",
  "name": "My provider",
  "version": "1.0.0",
  "author": "You",
  "description": "Search and stream Example Music.",
  "entry": "main.js",
  "permissions": ["networkInternet"],
  "providers": [
    {
      "id": "myprovider",
      "name": "My provider",
      "streaming": true,
      "functions": ["search", "streamUri", "lyrics"],
      "icon": "icon.svg"
    }
  ]
}
```

```js
var API = 'https://api.example.com';

function search(args) {
  if (!args.__response) {
    return {
      http: {
        method: 'GET',
        url: API + '/search?q=' + encodeURIComponent(args.query)
      }
    };
  }
  var body;
  try {
    body = JSON.parse(args.__response.body);
  } catch (error) {
    return {ok: false, error: 'Example returned unreadable JSON.'};
  }
  var songs = [];
  for (var i = 0; i < body.results.length; i++) {
    var row = body.results[i];
    songs.push({
      id: String(row.id),
      title: row.title,
      artist: row.artist,
      album: row.album,
      durationMs: row.duration * 1000,
      artId: row.cover
    });
  }
  return {ok: true, songs: songs};
}

function streamUri(args) {
  return {ok: true, url: API + '/stream/' + encodeURIComponent(args.song.id)};
}

function lyrics(args) {
  return {ok: true, lrc: ''};
}
```

Install the folder, open **Connect a library**, and the provider appears in the picker. A declared function that is missing from `main.js` is an error; a function you never declared is simply answered with emptiness by the app.

## How a plugin call runs

JavaScript in the sandbox is **synchronous**: it has no `await`, `fetch`, `XMLHttpRequest` or timer API. A function either returns its answer or asks the host to make one request:

```js
function streamUri(args) {
  if (!args.__response) {
    return {
      http: {
        method: 'GET',
        url: 'https://api.example.com/track/' + encodeURIComponent(args.song.id)
      }
    };
  }
  var body = JSON.parse(args.__response.body);
  return {ok: true, url: body.url, headers: body.headers};
}
```

The host performs that request and calls the same function again with `args.__response` set:

```json
{
  "status": 200,
  "headers": { "content-type": "application/json" },
  "body": "…plain text…"
}
```

The body is always text, because not every service answers JSON. Each call may make at most **8** requests (`favouriteSongs` may make 64). The host applies a **12 s connect / 25 s receive** timeout, performs GETs through the device response cache (15 minutes by default), and drops a provider's cached listings after a write.

Each round trip re-sends the original arguments plus `__response`. Anything a chain must remember between steps lives in a module-level variable:

```js
var TOKEN = null;

function connect(args) {
  TOKEN = args.token;
  return {ok: true, auth: {token: TOKEN}};
}
```

Calls are serialised per plugin, so two providers in one plugin cannot interleave their state. State does not survive a reload, and nothing is shared between plugins.

Answers are `{ok: true, ...}` or `{ok: false, error: 'human text'}`. Never throw: an uncaught exception is reported as a crashed plugin, while an `ok: false` answer appears under that library's row and leaves every other library working.

## Manifest reference

The first keys are the runtime's own manifest; `providers` is GroovyBox's addition.

| Key | Required | Meaning |
|-----|----------|---------|
| `id` | yes | Unique reverse-domain id, e.g. `dev.example.myprovider`. It becomes the install folder name and the stored connection's address; changing it orphans existing connections. |
| `name` | yes | Plugin name; may be a translation key |
| `version` | no | Semver string, `1.0.0` by default |
| `author` | no | Shown in the plugin list |
| `description` | no | Plugin description; may be a translation key |
| `entry` | no | Entry file, `main.js` by default |
| `permissions` | no | Declare `networkInternet` so the host registers its digest and log helpers |
| `providers` | yes | One entry per connectable library |

### Provider entries

| Key | Required | Meaning |
|-----|----------|---------|
| `id` | yes | Provider id, unique inside the plugin; stored in `auth.providerId` |
| `name` | yes | Library name in the picker and settings |
| `streaming` | no | `true` for a service whose item ids are global across accounts |
| `functions` | no | Contract functions this provider implements; omit to mean all of them |
| `auth` | no | Sign-in declaration; see below |
| `requiresAuth` | no | Legacy shorthand for `"auth": {"type": "credentials"}` |
| `icon` | no | SVG path relative to the plugin folder |
| `iconSvg` | no | Inline SVG markup instead of a file |
| `options` | no | Per-connection settings |
| `lyricsWeight` | no | Trust score for `lyricCandidates` answers |
| `lyricsOrigin` | no | Origin label stored with lyrics this provider finds |

`functions` is enforced. A listed function that does not exist fails when called. An unlisted function is answered empty, so a stream-only provider does not litter the album pages with failures.

### What each capability unlocks

The app does not show controls a provider cannot answer. Declaring these functions changes the source's interfaces:

| Functions | Capability |
|-----------|------------|
| `isFavourite`, `setFavourite`, `favouriteSongs` | The heart: account favourites and their import |
| `searchCatalog`, `addToLibrary`, `editablePlaylists`, `addToPlaylist` | A store: catalogue search instead of library-only search, and adding to the account. Also requires the rating functions |
| `similarSongs` | Endless playback from the service's own neighbours |
| `lyricCandidates` | A lyrics source in the resolver |
| `landingShelves` | Provider-curated Explore shelves |
| `videoUri` | Video mode for tracks that carry one |

Base reads are always asked: `albums`, `album`, `albumSongs`, `artists`, `artistAlbums`, `playlists`, `playlistSongs`, `recentlyAdded`, `randomSongs`, `search`, `streamUri`. A provider that only streams can omit the browse functions and stay connectable; the pages that need them will be empty.

### Search vs. catalogue

Three similarly named functions answer different questions:

- `search` returns what the account **holds** (the library tab).
- `searchCatalogue` returns the service's **whole catalogue** of songs, held or not. Playback's cross-library fallback and cloud playlist rows use it.
- `searchCatalog` is the **store** search, returning songs, albums and playlists for adding to the account.

If a provider declares only one of `search` and `searchCatalogue`, each answers with the other. A cloud service whose search returns strangers should declare both and keep `search` narrow.

## Sign-in

`auth.type` can be `none`, `credentials`, `token`, `cookie`, `webview` or `qr`.

```json
"auth": { "type": "credentials" }
"auth": { "type": "token", "label": "API token" }
"auth": { "type": "cookie", "label": "Session cookie" }
"auth": {
  "type": "webview",
  "url": "https://music.example.com/login",
  "requiredCookies": ["MUSIC_U"],
  "cookieName": "MUSIC_U"
}
"auth": { "type": "qr", "prepare": "qrPrepare", "poll": "qrPoll" }
```

`token` and `cookie` show one field by default. A named field or a different set uses `fields`:

```json
"auth": {
  "type": "credentials",
  "fields": [
    { "key": "username", "label": "Username" },
    { "key": "password", "label": "password", "secret": true }
  ]
}
```

A `webview` login opens the provider's page in a native browser sheet. It stores the resulting `Cookie` header under `cookieName` (`cookie` by default) and passes it to `connect` as `args[cookieName]`. `targetHost` defaults to the host of `url`; an empty `requiredCookies` accepts any cookie.

A `qr` provider implements two synchronous functions. The app polls every two seconds:

```js
function qrPrepare(args) {
  return {ok: true, image: 'data:image/png;base64,…', session: 'abc'};
}

function qrPoll(args) {
  return {ok: true, state: 801};
}
```

| State | Meaning |
|-------|---------|
| `800` | Code expired; the app reports a failure |
| `801` | Waiting for a scan |
| `802` | Scanned, waiting for confirmation |
| `803` | Authorized; include the `auth` map to store |

A provider that talks to a user-hosted server (an API bridge, for example) declares an address field. The connection's own `baseUrl` is the manifest id, so this is where the typed address is kept:

```json
"auth": {
  "type": "qr",
  "address": {
    "key": "bridge",
    "label": "Server address",
    "hint": "https://your-bridge.example.com"
  }
}
```

The address is passed to `connect` and the QR functions as `baseUrl`. Every later call reads it from `__groovybox_auth__.bridge`.

### `connect`

A provider that declares `connect` is called after a typed, WebView or QR sign-in. It can validate the session or exchange a short-lived credential for a long-lived one:

```js
function connect(args) {
  return {ok: true, auth: {token: args.token}, name: 'Example account'};
}
```

The returned `auth` map is stored and becomes `__groovybox_auth__` for every later call. A provider without `connect` stores its typed fields directly, so an API-token service needs no extra JavaScript.

## Provider options

Per-connection settings are declared in the manifest:

```json
"options": [
  {
    "key": "quality",
    "label": "Stream quality",
    "description": "Higher quality uses more bandwidth.",
    "type": "choice",
    "default": "320",
    "choices": [
      { "value": "128", "label": "128 kbps" },
      { "value": "320", "label": "320 kbps" }
    ]
  },
  { "key": "preferLossless", "label": "Prefer lossless", "type": "toggle", "default": "true" }
]
```

`type` is `choice`, `toggle` or `text`. The chosen values are read synchronously:

```js
function streamUri(args) {
  var quality = __groovybox_config__.options.quality || '320';
  return {ok: true, url: '…' + quality};
}
```

## Localisation

Ship one JSON file per language under `i18n/`, named like the app's own assets (`zh-CN.json`) or by language alone (`zh.json`). The app currently renders `en-US` and `zh-CN`; `en-US` is the fallback:

```json
{
  "provider": { "name": "Example Music" },
  "error": { "noStream": "Example has no stream for this track." }
}
```

Nested objects become dotted keys (`provider.name`, `error.noStream`). Write manifest values as keys:

```json
{
  "name": "plugin.name",
  "description": "plugin.description",
  "providers": [{ "id": "myprovider", "name": "provider.name" }]
}
```

The same fallback applies to `auth.note`, `auth.prompt`, address labels, field labels and option labels, descriptions and choices. An untranslated value falls back to the literal text.

`main.js` receives two globals before every call:

```js
function T(key, fallback) {
  var table = typeof __groovybox_i18n__ === 'object' ? __groovybox_i18n__ : null;
  var value = table ? table[key] : null;
  return typeof value === 'string' && value ? value : fallback;
}

return {ok: false, error: T('error.noStream', 'No stream for this track.')};
```

`__groovybox_locale__` is `{tag, language, country}` for the current UI language (`zh-CN`, `zh`, `CN`). Keep service content, such as titles and artist names, exactly as the service sends it.

## Icons

A provider may name an SVG beside `main.js`:

```json
"icon": "icon.svg"
```

The path is relative to the plugin folder; a file outside it is ignored, and an icon over 512 KiB is not read. Use `currentColor` for parts that should follow the theme. SVG scripts and external resources are not executed; the markup is only drawn.

Alternatively, put the markup in the manifest with `iconSvg`:

```json
"iconSvg": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\"><circle cx=\"12\" cy=\"12\" r=\"10\" fill=\"#2eb0c7\"/></svg>"
```

Both keys belong inside a provider entry: the runtime already gives a top-level `icon` a different meaning (a Material Symbols name).

## Function contract

Every function takes one object and returns an object. The answer shape is `{ok: true, ...}` on success.

### Library reads

| Function | Arguments | Answer |
|----------|-----------|--------|
| `albums` | `{limit, offset}` | `{ok, albums}` |
| `album` | `{albumId}` | `{ok, album}` |
| `albumSongs` | `{albumId}` | `{ok, songs}` |
| `artists` | `{}` | `{ok, artists}` |
| `artistAlbums` | `{artistId}` | `{ok, albums}` |
| `playlists` | `{}` | `{ok, playlists}` |
| `playlistSongs` | `{playlistId}` | `{ok, songs}` |
| `recentlyAdded` | `{limit}` | `{ok, albums}` |
| `randomSongs` | `{size}` | `{ok, songs}` |
| `search` | `{query, limit}` | `{ok, songs}` with what the account holds |
| `searchCatalogue` | `{query, limit}` | `{ok, songs}` from the whole service |
| `digest` | `{}` | `{ok, tracks}` with how many tracks the account holds |

### Playback and lyrics

| Function | Arguments | Answer |
|----------|-----------|--------|
| `streamUri` | `{song}` | `{ok, url, headers?}` or `{ok, previewUrl}` |
| `videoUri` | `{song}` | `{ok, url, headers?, aspectRatio?}` with muxed audio and video |
| `lyrics` | `{song}` | `{ok, lrc, translation?}`; an empty `lrc` means none |

`streamUri` is asked per play, so a minted URL can expire. Answering `previewUrl` says the track is behind a paywall; the app plays the excerpt only when no other library has the full recording. `headers` are applied when the stream opens, without another request.

### Rating, catalogue and discovery

| Function | Arguments | Answer |
|----------|-----------|--------|
| `favouriteSongs` | `{}` | `{ok, songs}` |
| `isFavourite` | `{song}` | `{ok, value}` |
| `setFavourite` | `{song, value}` | `{ok}` |
| `similarSongs` | `{song, limit}` | `{ok, songs}` |
| `landingShelves` | `{}` | `{ok, shelves}` |
| `searchCatalog` | `{query, limit}` | `{ok, songs, albums, playlists}` |
| `addToLibrary` | `{kind, ids}` | `{ok, added}`; `kind` is `songs`, `albums` or `playlists` |
| `editablePlaylists` | `{}` | `{ok, playlists}` |
| `addToPlaylist` | `{playlist, song}` | `{ok}` |
| `lyricCandidates` | `{query, limit}` | `{ok, rows}`, each row `{song, titles?}` |

### Sign-in

| Function | Arguments | Answer |
|----------|-----------|--------|
| `connect` | `{baseUrl, ...declaredFields, authType}` | `{ok, auth}` |
| `qrPrepare` | `{baseUrl}` | `{ok, image, session?}` |
| `qrPoll` | `{baseUrl, session?}` | `{ok, state, auth?}` |

### Shapes

```js
song = {
  id, title, artist, artistId?, album?, albumId?, artId?,
  artAspectRatio?, videoAspectRatio?, durationMs?, track?,
  discNumber?, year?
}

album = {id, name, artist?, artistId?, artId?, songCount?, durationMs?, year?}
artist = {id, name, artId?, albumCount?}
playlist = {id, name, owner?, songCount?, durationMs?, artId?}
shelf = {title, reason?, featured?, songs?, albums?, playlists?}
```

`id` is opaque to the app; use whatever the service uses, as long as calling the provider with the same id later addresses the same item. `artId` is a full cover URL. A literal `{size}` in it is replaced with the pixel size the app needs; `artAspectRatio` is the cover's width over height when it is not square (`16/9` for a video thumbnail). `videoAspectRatio` marks a track that can be watched.

`lyricCandidates` returns candidates. The app ranks the rows with its own title and artist matching, then asks `lyrics` for the survivors, so a provider cannot promote a different recording by ordering its results. A provider may declare `lyricsWeight` (the app's trust score) and `lyricsOrigin` (the stored origin label).

## Host calls

Three synchronous helpers are available in the sandbox:

```js
sendMessage('api:groovybox:md5', JSON.stringify({value: text}));  // hex MD5
sendMessage('api:groovybox:sha1', JSON.stringify({value: text})); // hex SHA-1
sendMessage('api:groovybox:log', JSON.stringify({level: 'info', message: text}));
```

They exist because a signature has to be computed before the call returns and the sandbox has no crypto. The log call is also the easiest way to debug a plugin during development. The host registers these helpers only for a plugin whose manifest declares `networkInternet`; network requests themselves are always performed by the host.

## Security and limits

- A plugin sees only its own sandbox, its own persisted auth and options, and the three host calls above. It cannot read the filesystem, the app database, other libraries or another plugin's state.
- It has no direct network access. Every HTTP request is performed by the host with its timeout, caching and error policy. GET answers are cached under the plugin/provider pair; a write invalidates that provider's cached listings. Any URL and method the plugin names are allowed, so a plugin's trustworthiness is the user's decision.
- Calls are serialised per plugin, and there is no JavaScript execution watchdog: an infinite loop in synchronous plugin code hangs that plugin's call.
- Plugins run only on native platforms. A web build has no runtime, so it reports plugins as unavailable instead of offering an install it cannot run.
- A plugin cannot ship as part of the app. `plugins/` is not a Flutter asset, so `flutter build` never includes these resolvers.
- A failing provider affects only its own rows. Other libraries keep working, and a manifest that cannot be read stays installed with its error shown in Settings. A plugin that crashes on load is quarantined and starts disabled.
- Installing from a ZIP refuses paths that escape the extraction folder. Marketplace installs verify the publisher's SHA-256 checksum when the feed publishes one; there is no publisher signature or trust model beyond that.
- Installing a plugin whose `id` is already present replaces the folder. There is no version comparison and no update check.

## Packaging and installing

A plugin package is a ZIP whose root holds `manifest.json` and `main.js`. The archive may wrap everything in one folder instead; both a root manifest and a single wrapped folder are accepted. A ZIP without a usable manifest installs nothing.

During development, point **Install from folder** at the source folder, then use **Reload** after editing. A production package is the same folder zipped.

Published packages live in the GroovyBox marketplace. A marketplace mod is exactly this plugin package; DLC entries are listed but not consumable by the app.

## Gotchas

- JavaScript is synchronous. A function that needs an `await` cannot use one; return an HTTP request instead.
- `args.__response.body` is always text, even for JSON. Parse it yourself, and handle the service's non-JSON answers.
- The host re-sends the original arguments on every round trip. Do not rely on mutating `args` between steps; use module-level variables.
- Never throw for an expected failure. Return `{ok: false, error}` so the library row can show it.
- `searchCatalogue` (songs) and `searchCatalog` (store: songs, albums, playlists) are different functions.
- The store capability builds on ratings. The current UI does not offer a store without the favourite functions.
- `streaming: true` shares one Library Sync mirror across every account of that provider. Use `false` for a user-hosted server whose item ids are local to that server.
- The extracted NetEase and YouTube Music plugins use the same `dev.groovybox.*` ids as the former built-ins. Installing one shadows the built-in declaration, and existing connections keep working.
