---
title: 编写插件
description: 为 GroovyBox 编写 JavaScript 曲库提供方：从清单、沙箱契约到登录、本地化与打包
---

# 编写插件

GroovyBox 可以加载用 JavaScript 编写的曲库提供方。插件是一个包含 `manifest.json` 与 `main.js` 的文件夹，清单里声明的每个提供方都会成为可连接的曲库，与内置来源并列。插件在沙箱中运行：它描述请求，由宿主代为执行。运行时在 Android、Windows 与 Linux 上是 QuickJS，在 iOS 与 macOS 上是 JavaScriptCore。

示例插件不会随应用一起分发。某个服务的 API 变化只会让对应插件失效，其他曲库仍然工作。

## 插件是什么

插件文件夹的结构如下：

```
myprovider/
  manifest.json
  main.js
  icon.svg
  i18n/
    en-US.json
    zh-CN.json
```

`manifest.json` 与 `main.js` 是必需的，图标与翻译文件可选。安装后，应用会把插件复制到 `{appSupport}/plugins/<插件 id>` 并从那里加载。

在**设置 → 插件**中安装：

| 操作 | 可用平台 |
|------|----------|
| **从文件夹安装** | 能返回真实文件路径的桌面平台 |
| **从 ZIP 安装** | 所有平台，包括 Android 与 iOS |
| **浏览市场** | 所有能联网的平台 |
| **重新加载** | 在磁盘上替换插件文件之后 |

仓库自带五个参考提供方：`kugou/`、`kuwo/`、`bilibili/`、`netease/` 与 `ytmusic/`。它们展示了多步 HTTP 链、请求签名、扫码与 WebView 登录，以及歌词查询。

## 快速开始

一个最小提供方只需要清单和两三个函数。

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

安装这个文件夹，打开**连接曲库**，提供方就会出现在选择器中。清单声明了但 `main.js` 里不存在的函数会在调用时报错；未声明的函数由应用直接返回空结果。

## 一次插件调用如何执行

沙箱里的 JavaScript 是**同步**的：没有 `await`、`fetch`、`XMLHttpRequest` 或定时器 API。函数要么直接返回结果，要么请宿主发起一次请求：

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

宿主执行请求后，会带着 `args.__response` 再次调用同一个函数：

```json
{
  "status": 200,
  "headers": { "content-type": "application/json" },
  "body": "…plain text…"
}
```

响应体始终是文本，因为并非每个服务都返回 JSON。每次调用最多发起 **8** 个请求（`favouriteSongs` 最多 64 个）。宿主会施加 12 秒连接、25 秒接收的超时；GET 请求会经过设备响应缓存（默认 15 分钟），写操作会让该提供方的缓存列表失效。

每次往返都会重新发送原始参数并附上 `__response`。链路中需要记住的内容放在模块级变量里：

```js
var TOKEN = null;

function connect(args) {
  TOKEN = args.token;
  return {ok: true, auth: {token: TOKEN}};
}
```

调用按插件串行化，因此同一插件的两个提供方不会交错修改状态。状态不会在重新加载后保留，插件之间也不共享任何内容。

答案只有两种：`{ok: true, ...}` 或 `{ok: false, error: 'human text'}`。不要抛出异常：未捕获的异常会被报告为插件崩溃，而 `ok: false` 只会显示在该曲库行下，其他曲库继续工作。

## 清单参考

前几个键属于运行时自己的清单，`providers` 是 GroovyBox 增加的字段。

| 键 | 必需 | 含义 |
|----|------|------|
| `id` | 是 | 唯一的反向域名 id，例如 `dev.example.myprovider`。它同时是安装文件夹名与已保存连接的地址；修改它会让现有连接找不到插件。 |
| `name` | 是 | 插件名，可以是翻译键 |
| `version` | 否 | 语义化版本，默认 `1.0.0` |
| `author` | 否 | 显示在插件列表中 |
| `description` | 否 | 插件描述，可以是翻译键 |
| `entry` | 否 | 入口文件，默认 `main.js` |
| `permissions` | 否 | 声明 `networkInternet` 后，宿主才会注册摘要与日志辅助函数 |
| `providers` | 是 | 每个可连接曲库一项 |

### 提供方条目

| 键 | 必需 | 含义 |
|----|------|------|
| `id` | 是 | 插件内唯一的提供方 id，保存在 `auth.providerId` |
| `name` | 是 | 选择器与设置中显示的曲库名 |
| `streaming` | 否 | 条目 id 在各账号间通用的服务设为 `true` |
| `functions` | 否 | 提供方实现的契约函数；省略表示全部 |
| `auth` | 否 | 登录声明，见下文 |
| `requiresAuth` | 否 | 旧写法，等价于 `"auth": {"type": "credentials"}` |
| `icon` | 否 | 相对插件文件夹的 SVG 路径 |
| `iconSvg` | 否 | 直接内联 SVG 标记 |
| `options` | 否 | 每个连接的设置 |
| `lyricsWeight` | 否 | `lyricCandidates` 答案的信任分 |
| `lyricsOrigin` | 否 | 该提供方找到的歌词所保存的来源名 |

`functions` 是强制的。声明了但未实现的函数会在调用时失败；未声明的函数返回空结果，因此只做流媒体的提供方不会让专辑页到处报错。

### 能力对应关系

应用不会显示提供方无法回答的控件。声明以下函数会改变来源实现的接口：

| 函数 | 能力 |
|------|------|
| `isFavourite`、`setFavourite`、`favouriteSongs` | 收藏：账号收藏及其导入 |
| `searchCatalog`、`addToLibrary`、`editablePlaylists`、`addToPlaylist` | 商店：目录搜索与加入账号。还需要收藏函数 |
| `similarSongs` | 由服务自己的相邻曲目延续播放 |
| `lyricCandidates` | 歌词解析器中的一个来源 |
| `landingShelves` | 提供方自选的探索页陈列 |
| `videoUri` | 支持视频的曲目进入视频模式 |

基础读取始终会被询问：`albums`、`album`、`albumSongs`、`artists`、`artistAlbums`、`playlists`、`playlistSongs`、`recentlyAdded`、`randomSongs`、`search`、`streamUri`。只做流媒体的提供方可以省略浏览函数，仍然可以连接；需要这些函数的页面会显示为空。

### 搜索与目录

三个名字相近的函数回答不同的问题：

- `search` 返回账号**持有**的内容（曲库标签页）。
- `searchCatalogue` 返回服务的**整个目录**，无论账号是否持有。播放的跨曲库回退与云端播放列表条目会使用它。
- `searchCatalog` 是**商店**搜索，返回歌曲、专辑与播放列表，用于加入账号。

如果提供方只声明了 `search` 与 `searchCatalogue` 中的一个，两者会互相代答。搜索会返回陌生内容的云服务应同时声明两者，并把 `search` 限制在账号持有范围内。

## 登录

`auth.type` 可以是 `none`、`credentials`、`token`、`cookie`、`webview` 或 `qr`。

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

`token` 与 `cookie` 默认只显示一个字段。需要命名字段或不同字段集时使用 `fields`：

```json
"auth": {
  "type": "credentials",
  "fields": [
    { "key": "username", "label": "Username" },
    { "key": "password", "label": "password", "secret": true }
  ]
}
```

`webview` 登录会在原生浏览器面板中打开提供方页面，把得到的 `Cookie` 头保存在 `cookieName` 下（默认 `cookie`），并以 `args[cookieName]` 传给 `connect`。`targetHost` 默认取 `url` 的主机；`requiredCookies` 为空时接受任何 Cookie。

`qr` 提供方实现两个同步函数，应用每两秒轮询一次：

```js
function qrPrepare(args) {
  return {ok: true, image: 'data:image/png;base64,…', session: 'abc'};
}

function qrPoll(args) {
  return {ok: true, state: 801};
}
```

| 状态 | 含义 |
|------|------|
| `800` | 二维码过期，应用报告失败 |
| `801` | 等待扫码 |
| `802` | 已扫码，等待确认 |
| `803` | 已授权，附带要保存的 `auth` 映射 |

连接自建服务器的提供方（例如 API 桥接）可以声明地址字段。连接自身的 `baseUrl` 是清单 id，因此输入的地址保存在这里：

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

地址会以 `baseUrl` 传给 `connect` 与二维码函数。之后的每次调用都从 `__groovybox_auth__.bridge` 读取。

### `connect`

声明了 `connect` 的提供方会在输入、WebView 或扫码登录之后被调用。它可以验证会话，或把短期凭据换成长期凭据：

```js
function connect(args) {
  return {ok: true, auth: {token: args.token}, name: 'Example account'};
}
```

返回的 `auth` 映射会被保存，并成为之后每次调用的 `__groovybox_auth__`。没有 `connect` 的提供方会直接保存输入的字段，因此只使用 API 令牌的服务不需要额外 JavaScript。

## 提供方选项

每个连接的设置写在清单中：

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

`type` 可以是 `choice`、`toggle` 或 `text`。选中的值同步读取：

```js
function streamUri(args) {
  var quality = __groovybox_config__.options.quality || '320';
  return {ok: true, url: '…' + quality};
}
```

## 本地化

在 `i18n/` 下为每种语言提供一个 JSON 文件，命名方式与应用自己的资源一致（`zh-CN.json`），或只写语言（`zh.json`）。应用目前渲染 `en-US` 与 `zh-CN`，并以 `en-US` 作为回退：

```json
{
  "provider": { "name": "Example Music" },
  "error": { "noStream": "Example has no stream for this track." }
}
```

嵌套对象会变成点分键（`provider.name`、`error.noStream`）。清单中的文案写成键：

```json
{
  "name": "plugin.name",
  "description": "plugin.description",
  "providers": [{ "id": "myprovider", "name": "provider.name" }]
}
```

同样的回退规则适用于 `auth.note`、`auth.prompt`、地址标签、字段标签，以及选项的标签、描述与选项值。没有翻译的值会回退为字面文本。

`main.js` 在每次调用前会收到两个全局变量：

```js
function T(key, fallback) {
  var table = typeof __groovybox_i18n__ === 'object' ? __groovybox_i18n__ : null;
  var value = table ? table[key] : null;
  return typeof value === 'string' && value ? value : fallback;
}

return {ok: false, error: T('error.noStream', 'No stream for this track.')};
```

`__groovybox_locale__` 是当前界面语言的 `{tag, language, country}`（`zh-CN`、`zh`、`CN`）。服务内容（标题、歌手名）保持服务返回的原样。

## 图标

提供方可以指定 `main.js` 旁边的 SVG：

```json
"icon": "icon.svg"
```

路径相对插件文件夹；文件夹之外的文件会被忽略，超过 512 KiB 的图标不会被读取。需要跟随主题的部分使用 `currentColor`。SVG 脚本与外部资源不会执行，只绘制标记。

也可以把标记直接写进清单的 `iconSvg`：

```json
"iconSvg": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 24 24\"><circle cx=\"12\" cy=\"12\" r=\"10\" fill=\"#2eb0c7\"/></svg>"
```

这两个键都放在提供方条目里：运行时对顶层 `icon` 另有含义（Material Symbols 名称）。

## 函数契约

每个函数接收一个对象并返回一个对象。成功时答案形如 `{ok: true, ...}`。

### 曲库读取

| 函数 | 参数 | 答案 |
|------|------|------|
| `albums` | `{limit, offset}` | `{ok, albums}` |
| `album` | `{albumId}` | `{ok, album}` |
| `albumSongs` | `{albumId}` | `{ok, songs}` |
| `artists` | `{}` | `{ok, artists}` |
| `artistAlbums` | `{artistId}` | `{ok, albums}` |
| `playlists` | `{}` | `{ok, playlists}` |
| `playlistSongs` | `{playlistId}` | `{ok, songs}` |
| `recentlyAdded` | `{limit}` | `{ok, albums}` |
| `randomSongs` | `{size}` | `{ok, songs}` |
| `search` | `{query, limit}` | `{ok, songs}`，账号持有的内容 |
| `searchCatalogue` | `{query, limit}` | `{ok, songs}`，整个服务的内容 |
| `digest` | `{}` | `{ok, tracks}`，账号持有的曲目数量 |

### 播放与歌词

| 函数 | 参数 | 答案 |
|------|------|------|
| `streamUri` | `{song}` | `{ok, url, headers?}` 或 `{ok, previewUrl}` |
| `videoUri` | `{song}` | `{ok, url, headers?, aspectRatio?}`，音视频混流 |
| `lyrics` | `{song}` | `{ok, lrc, translation?}`；`lrc` 为空表示没有歌词 |

`streamUri` 每次播放都会询问，因此生成的地址可以过期。返回 `previewUrl` 表示曲目在付费墙后；只有当其他曲库都没有完整录音时，应用才播放这段试听。`headers` 在打开流时应用，不会再发一次请求。

### 收藏、目录与发现

| 函数 | 参数 | 答案 |
|------|------|------|
| `favouriteSongs` | `{}` | `{ok, songs}` |
| `isFavourite` | `{song}` | `{ok, value}` |
| `setFavourite` | `{song, value}` | `{ok}` |
| `similarSongs` | `{song, limit}` | `{ok, songs}` |
| `landingShelves` | `{}` | `{ok, shelves}` |
| `searchCatalog` | `{query, limit}` | `{ok, songs, albums, playlists}` |
| `addToLibrary` | `{kind, ids}` | `{ok, added}`；`kind` 为 `songs`、`albums` 或 `playlists` |
| `editablePlaylists` | `{}` | `{ok, playlists}` |
| `addToPlaylist` | `{playlist, song}` | `{ok}` |
| `lyricCandidates` | `{query, limit}` | `{ok, rows}`，每行 `{song, titles?}` |

### 登录

| 函数 | 参数 | 答案 |
|------|------|------|
| `connect` | `{baseUrl, ...declaredFields, authType}` | `{ok, auth}` |
| `qrPrepare` | `{baseUrl}` | `{ok, image, session?}` |
| `qrPoll` | `{baseUrl, session?}` | `{ok, state, auth?}` |

### 数据结构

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

`id` 对应用来说是不透明的；只要以后用同一个 id 调用提供方能指向同一条目，就可以使用服务自己的 id。`artId` 是完整的封面地址，其中的字面 `{size}` 会被替换成应用需要的像素尺寸；`artAspectRatio` 是非方形封面的宽高比（视频缩略图为 `16/9`）。`videoAspectRatio` 标记可观看的曲目。

`lyricCandidates` 返回候选，最终由应用排序。应用会用自己的标题与歌手匹配规则排列结果，再向幸存者询问 `lyrics`，因此提供方无法通过调整返回顺序来推广另一版录音。提供方可以声明 `lyricsWeight`（应用的信任分）与 `lyricsOrigin`（保存的来源名）。

## 宿主调用

沙箱里提供三个同步辅助函数：

```js
sendMessage('api:groovybox:md5', JSON.stringify({value: text}));  // hex MD5
sendMessage('api:groovybox:sha1', JSON.stringify({value: text})); // hex SHA-1
sendMessage('api:groovybox:log', JSON.stringify({level: 'info', message: text}));
```

签名必须在函数返回前算出来，而沙箱没有加密库，所以需要这两个摘要函数。日志函数也是开发时最方便的调试手段。只有清单声明了 `networkInternet` 的插件才会获得这些辅助函数；网络请求本身始终由宿主执行。

## 安全与限制

- 插件只能看到自己的沙箱、已保存的认证与选项，以及上面三个宿主函数。它无法读取文件系统、应用数据库、其他曲库或其他插件的状态。
- 插件没有直接网络访问。所有 HTTP 请求由宿主执行，并遵循宿主的超时、缓存与错误策略。GET 答案按插件与提供方缓存；写操作会让该提供方的缓存列表失效。插件可以请求任意地址与方法，因此是否信任插件由用户决定。
- 调用按插件串行化，并且没有 JavaScript 执行看门狗：同步代码里的死循环会挂起该插件的调用。
- 插件只在原生平台运行。网页版没有运行时，会直接报告插件不可用，而不是提供一个装上也跑不起来的功能。
- 插件不能随应用一起分发。`plugins/` 不是 Flutter 资源，`flutter build` 不会包含这些解析器。
- 提供方失败只影响它自己的行。其他曲库继续工作；无法读取的清单仍会保持安装状态，并在设置中显示错误。加载时崩溃的插件会被隔离，并以禁用状态启动。
- 从 ZIP 安装会拒绝逃出解压目录的路径。市场安装会在发布方提供校验和时验证 SHA-256；除此之外没有发布方签名或信任模型。
- 安装一个已存在同 `id` 的插件会替换原文件夹。没有版本比较，也没有更新检查。

## 打包与安装

插件包是一个 ZIP，根目录包含 `manifest.json` 与 `main.js`。归档也可以把所有内容包在一个文件夹里；根目录清单与单一包装文件夹都会被接受。没有可用清单的 ZIP 不会安装任何内容。

开发时把**从文件夹安装**指向源码目录，修改后使用**重新加载**。发布包就是同一个文件夹压缩成 ZIP。

发布的包位于 GroovyBox 市场。市场中的 mod 就是这种插件包；DLC 条目会列出，但应用目前无法使用。

## 注意事项

- JavaScript 是同步的。需要等待异步结果的函数无法使用 `await`，应改为返回 HTTP 请求。
- `args.__response.body` 始终是文本，即使是 JSON。自行解析，并处理服务的非 JSON 答案。
- 宿主每次往返都会重新发送原始参数。不要在步骤之间依赖修改 `args`，请使用模块级变量。
- 预期内的失败不要抛出异常。返回 `{ok: false, error}`，曲库行才能显示它。
- `searchCatalogue`（歌曲）与 `searchCatalog`（商店：歌曲、专辑、播放列表）是不同的函数。
- 商店能力建立在收藏能力之上。当前界面不提供没有收藏函数的商店。
- `streaming: true` 会让该提供方的所有账号共享同一个曲库同步镜像。条目 id 只在该服务器内有意义的自建服务应设为 `false`。
- 抽取出来的网易云与 YouTube Music 插件沿用原内置实现的 `dev.groovybox.*` id。安装后会覆盖内置声明，现有连接继续工作。
