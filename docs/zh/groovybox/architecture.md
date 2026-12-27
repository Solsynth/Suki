---
title: GroovyBox 的工作原理
description: 深入了解 GroovyBox：启动流程、状态管理、本地数据库、统一曲库、播放、歌词、Solink 与曲库同步
---

# GroovyBox 的工作原理

GroovyBox 是一个 Flutter 应用，自身没有独立后端。云端功能依赖 Solar Network：Solarpass 提供账号，Pulsar 保存播放列表、收藏、歌词投稿与曲库同步镜像。其余数据保存在设备上的 SQLite 数据库里，每项功能要么读取数据库，要么向已连接的曲库提问，要么代表你与 Pulsar 通信。

插件系统单独成页，见[编写插件](./plugins.md)。

## 应用结构

| 层 | 技术 | 位置 |
|----|------|------|
| 界面 | Flutter + Material 3，自有设计系统 | `lib/screens/`、`lib/shell/`、`lib/widgets/` |
| 状态 | Riverpod（`hooks_riverpod`，生成的 provider） | `lib/core/`、`lib/library/providers.dart` |
| 导航 | `auto_route`，带路由外壳与五个标签页 | `lib/core/router.dart` |
| 数据库 | Drift + SQLite | `lib/data/local/` |
| 曲库来源 | 每个提供方一个适配器，统一在小契约之后 | `lib/library/*_adapter.dart` |
| 播放 | `media_kit`（libmpv）、`audio_service`、MusicKit | `lib/player/` |
| 账号与云端 | Solarpass OIDC、Pulsar、曲库同步 | `lib/solarpass/`、`lib/pulsar/`、`lib/library_sync/` |
| 插件 | QuickJS / JavaScriptCore 沙箱 | `lib/library/plugins/` |
| 桌面 | 所有窗口共享一个引擎 | `lib/desktop/`、`multiview_desktop` |

## 启动流程

`lib/main.dart` 在第一帧之前做了不少工作：

1. 安装 `GroovyBoxBinding`（把嵌套的生命周期变化延后处理）和平台错误记录器，避免发布版静默退出。
2. 配置图片缓存，避免封面密集的首屏把刚解码的图片挤出缓存。
3. 以 500 毫秒为上限读取一次网络状态。离线启动直接进入离线模式，而不是先画一帧在线首页再替换。
4. 初始化已保存的语言、`MediaKit`、音频会话与 `AudioService`。媒体处理器必须先于界面存在，因为系统可能在第一帧绘制前就把耳机按键交给应用。
5. 打开 Drift 数据库并执行 `SELECT 1`，让被拒绝的文件在启动时暴露，而不是在第一首歌播放时卡顿。数据库失败不是致命的：应用仍能播放，只是不保留历史。
6. 读取 `SharedPreferences`，解析本地音乐、下载与封面缓存目录，并启动插件宿主，因为已保存的插件连接必须在界面读取曲库列表前完成解析。
7. 创建一个 `ProviderContainer`，覆盖偏好、网络状态、音频处理器、数据库、本地曲库路径、下载与封面缓存，然后交给 `UncontrolledProviderScope`。

桌面端通过 `runMultiApp` 把同一个容器交给每个窗口。主窗口、迷你播放器和桌面歌词窗口是同一引擎、同一 provider 图上的视图，不是独立应用。

## 状态与导航

- Provider 使用 `riverpod_annotation` 编写，`*.g.dart` 由 `dart run build_runner build` 生成。找不到 provider 通常意味着生成文件过期。
- `auto_route` 生成 `router.gr.dart`。外壳有五个标签页（探索、搜索、曲库、Network、设置），各自维护导航栈；正在播放页是外壳之上的根路由。
- 语言由 `easy_localization` 处理，支持 `en-US` 与 `zh-CN`。`GroovyBoxApp` 用语言作为路由子树的 key，`currentAppLocaleTag` 则把同一个标签暴露给没有 `BuildContext` 的代码（插件运行时就会读取它）。
- 主题由种子色按 Material 3 生成。开启动态取色时，种子色跟随当前封面：`coverSeedProvider` 解码小尺寸封面、挑出可用颜色，并缓存最近的结果，切回上一首时无需重新下载。关闭动态取色或曲目没有可用封面时，种子色回退到 GroovyBox 的浅灰品牌色（`kBrandLightGray`）。

## 本地数据库

Drift 把数据存放在应用支持目录下的 `library.sqlite`，启用 WAL 与外键约束。当前 schema 版本为 14，按版本逐级迁移。

| 表 | 内容 |
|----|------|
| `Tracks` | 一条标准曲目：可空元数据、唯一的 `fingerprint`、时间戳 |
| `TrackLinks` | 每个来源副本一行：`(sourceId, externalId)` 指向标准曲目，另有专辑、歌手与封面 id |
| `FavouriteTracks`、`CollectionFavourites` | 设备自己的收藏 |
| `LocalPlaylists`、`LocalPlaylistEntries` | 设备播放列表 |
| `LyricsEntries` | 已存歌词、来源、缓存的翻译语言与引擎 |
| `PlayEvents` | 只追加的播放记录，含收听位置、是否完成与同步时钟 |
| `PlaybackSessions` | 单例的队列、位置、随机与重复快照 |
| `LocalFiles` | 复制进应用存储的导入文件 |
| `Downloads` | 为离线播放保留的流媒体副本 |
| `HttpCache`、`LibrarySnapshots` | 单请求缓存与合并页面快照 |

两条规则保证曲库稳定：

- 已连接的曲库及其密钥保存在 `SharedPreferences` 的 `app_sources` 中，由 `SourceStore` 管理，凭据不会进入数据库。`TrackLinks` 不设指向来源表的外键，因此移除曲库只会删除它的链接，标准曲目、歌词与历史仍然保留。
- 标准曲目由指纹识别。服务器的条目 id 属于链接。指纹是规范化后的歌手、标题加上时长分桶；匹配时优先 MusicBrainz id，其次完全相同的指纹，最后是基础指纹加几秒容差。第二个曲库的副本会链接到同一行，因此更换服务器不会丢失播放历史。

## 曲库层

每个连接都是一个 `SourceConfig`，包含设备内 `id`、`LibraryKind`、地址（插件则是清单 id）与认证映射。`LibraryAdapter` 负责把凭据变成配置、把配置变成 `LibrarySource`。

`LibrarySource` 提供中立的读取：专辑、专辑曲目、歌手、播放列表、最近添加、随机曲目、仅限已持有的搜索、歌词、流地址与封面地址。其余能力都是可选接口：

| 接口 | 提供的能力 |
|------|------------|
| `RatedSource` | 收藏：读取、写入、导入 |
| `SimilarSource` | 队列结束后继续播放的相似曲目 |
| `StationSource` | 由种子曲目生成无限电台 |
| `WholeLibrarySource` | 按专辑枚举整个曲库，用于批量下载 |
| `CatalogueSource` | 搜索账号并未持有的完整目录 |
| `ResolvedStreamSource` | 每次请求时生成播放地址 |
| `VideoStreamSource` | 带音轨的视频流 |
| `ExtendableSource` | 商店搜索、加入曲库、加入播放列表 |
| `CuratedSource` | 提供方自选的首页陈列 |
| `PlatformPlayedSource` | 把播放交给平台播放器 |

调用方只询问能力，不询问类型。Subsonic 服务器实现收藏与相似曲目；插件只实现清单声明的部分；Apple Music 把播放交给 MusicKit。

内置适配器：

| 类型 | 登录方式 | 说明 |
|------|----------|------|
| `subsonic` | 加盐令牌（`t = md5(password + salt)`） | Navidrome、Gonic、Airsonic 及兼容服务器 |
| `jellyfin` | `AuthenticateByName`，Bearer 会话 | 原生条目 id 与 `/Similar` |
| `netease` | 通过自建 API 桥接扫码 | 现在通过插件选择器提供 |
| `youtubeMusic` | 游客、Cookie 或 WebView | InnerTube，以插件声明形式提供 |
| `appleMusic` | 系统 MusicKit 授权 | 通过 `ApplicationMusicPlayer` 播放 |
| `local` | 无，只需一个文件夹 | 导入文件进入设备数据库 |
| `plugin` | 由清单声明 | 见[编写插件](./plugins.md) |

### 聚合

`LibraryAggregator` 把一次读取分发到所有已连接曲库，并按连接顺序合并结果。失败的来源会被报告但不贡献内容；只有全部来源都失败时页面才会失败。描述曲库**持有**内容的读取会把歌曲收进标准目录；搜索与随机读取不会，因为它们可能返回账号并不拥有的内容。

身份匹配负责在合并时去重。入库规则严格，查找规则则刻意宽松：

- `TrackIdentity.matches` 是入库规则：MusicBrainz id 相同、指纹相同，或基础指纹相同且时长相差不超过四秒。
- `couldBeSameRecording` 与 `couldBeSameAct` 是跨曲库回退使用的查找规则。它们允许客串署名、版本后缀、罗马化或艺名不同，并且完全忽略专辑。

### 搜索与回退

`search` 回答账号持有的内容。`CatalogueSource.searchCatalogue` 回答服务的整个目录，只在“找一处能播放的地方”时使用：播放回退与云端播放列表条目。

某首歌无法播放时，`findCopies` 会把目录中已知的副本与其他曲库的实时搜索合并。它优先当前曲目自己的来源，其次是署名同一歌手的副本，最后按连接顺序排列。付费副本抛出 `PreviewOnlyException` 时会被视为不可播放，继续尝试下一份。

### 缓存

界面与网络之间有三层缓存：

- `ResponseCache` 按来源缓存 GET 响应，策略从不禁用到长期。缓存键会去掉凭据类查询参数，网络不可达时可以返回过期答案。
- `SnapshotCache` 保存合并后的页面，先于任何请求绘制，再在后台刷新。
- `ArtworkCache` 按封面句柄而不是 URL 保存封面，因此提供方轮换签名图片地址时仍能命中。

## 播放

`Playback` 是一个常驻的 Riverpod notifier，实现 `AudioTransport`。它持有唯一的 `media_kit` 播放器，并暴露不可变的 `PlaybackState`；没有任何 widget 直接订阅 libmpv。

打开曲目时依次尝试：已下载文件、本地文件（离线）、首选曲库的副本、曲目自己的来源、`findCopies` 找到的其他副本，最后由 `ResolvedStreamSource` 即时生成地址。

两个播放器让过渡成立：

- 下一首会在当前曲目结束前预加载。交叉淡化在结束前几秒开始；关闭交叉淡化时，预加载的播放器在边界接管；无缝播放与交叉淡化都关闭时保留一秒间隔。
- 在 libmpv 支持的平台上把 `gapless-audio` 设为 `always`。

音色控制是一条 libmpv 音频滤镜链：

- 31 Hz 到 16 kHz 的 10 段均衡器，带预设。
- 滤镜链末尾的 `loudnorm=I=-16`，用于流媒体响度标准化。
- 每个播放器的左右声道平衡。
- 全平设置不会安装任何滤镜链，避免把重采样器放进路径。

Apple Music 是例外。它的曲目由平台播放器播放（macOS 14+/iOS 15+ 上的 `ApplicationMusicPlayer`，其他平台上的 MusicKit JS），平台接管播放时应用的 `GroovyBoxAudioHandler` 会发布 `idle`，避免系统为同一声音显示两个正在播放条目。

`PlayTracker` 在曲目开始时写入一条 `PlayEvents`，每十秒记录一次检查点，保留最远位置并按顺序应用写入。数据库失败不会阻塞播放，只会损失历史。

下载与导入不同。导入把用户拥有的文件复制进本地曲库；下载把流媒体复制进应用存储并记住来源链接，删除时只删除字节。播放会先检查下载。

视频模式使用平台视频表面与 `VideoStreamSource` 提供的混流地址；视频能力按平台可选。

## 歌词

解析器以标准曲目为键，因此第二个服务器上的同一首歌能找到同一份歌词。

1. 已保存的答案直接胜出，包括“没人有”这一结果，因此重播不会再次访问网络。
2. 否则按权重从高到低询问：账号所在的 Pulsar 集群、已连接的提供方（网易云、插件）、LRCLIB 与正在播放的来源。
3. 候选按权重 × 准确度排序；逐行歌词优于纯文本；当手头最佳答案无法被超越时停止。
4. 只获取获胜行的 `lyrics`，结果以获胜来源的名字保存。

`LyricsEnricher` 在本地添加注音（日文、中文、韩文），并通过已登录的 Pulsar 服务器添加逐行翻译。翻译会连同目标语言与引擎一起缓存。没有歌词是正常情况。

## Solink 与曲库同步

Solarpass 是针对 Solar Network 的 OIDC。默认服务器为 `https://api.solian.app`，客户端为 `groovybox`，两者都能在**服务器设置**中修改。登录支持浏览器授权码 PKCE 流程与 RFC 8628 设备码流程，并使用刷新令牌续期。令牌与账号保存在偏好中。

登录后，应用通过 `/<服务器>/pulsar` 访问 Pulsar：

- 在线状态与 Scrobble。正在播放会以短去抖与心跳上报；收听达到 25% 或 30 秒才计入，短于 30 秒的曲目从不上报。失败的 Scrobble 会在偏好中排队，网络恢复后从最旧的开始上传。
- Solink 收藏与播放列表。账号是记录本身，设备写入是尽力而为。云端与本地播放列表会合并显示。
- 社交与元数据。好友在线状态与历史、评论与评分、歌手与专辑元数据、歌词投稿、分享链接与收听统计。
- Apple Music 令牌。MusicKit JS 使用的开发者令牌可以由服务器签发。

曲库同步是同一数据库之上的独立变更流。它推送与拉取标准曲目、非本地链接、歌词、播放记录、播放会话与一份设置文档，每批 500 条，并带时钟保护，避免设备自己的推送在下一次拉取时又覆盖自己。删除以墓碑形式传输。流媒体服务的同步 id 跨账号共享，服务器与本地文件夹则按连接区分。

它不同步来源配置与凭据、本地文件链接、下载、设备收藏、设备播放列表，以及 HTTP 与页面快照缓存。

## 离线

`NetworkStatus` 是应用唯一的在线/离线答案。离线时，远程来源会从读取中移除，首页替换为从数据库与缓存链接解析出的已下载专辑、歌手与曲目。Scrobble 与收藏写入会排队到网络恢复。本地曲库不受影响，始终可以回答。

## 插件

插件是一个包含清单与同步 JavaScript 入口的文件夹。宿主代理它的 HTTP 请求，提供摘要与日志，并把它的答案映射到所有内置适配器共用的 `LibrarySource` 接口。网页版无法运行插件。完整契约见[编写插件](./plugins.md)。

## 扩展应用

接入一个内置服务：

1. 在 `lib/library/` 中增加 `LibraryKind` 与适配器。
2. 实现 `LibrarySource` 以及该服务能回答的能力接口。
3. 在 `libraryAdapters` 中注册适配器，并把文案加入应用的翻译文件。
4. 如果新增了生成的 provider，运行 `dart run build_runner build`，然后运行 `flutter analyze` 与 `flutter test`。

如果服务只需要 HTTP 与 JSON 映射，直接写插件即可；它不需要 Flutter 构建，也不需要发布应用。

## 平台说明

- Windows、Linux 与 Android 版本通过 Solsynth Express 发布。支持 iOS 与 macOS；Apple Music 播放需要 macOS 14+ 或 iOS 15+。
- 桌面端在主窗口、置顶迷你播放器与桌面歌词之间共享一个引擎。关闭主窗口即退出应用。
- 网页版不是支持目标，插件也无法在其中运行。
