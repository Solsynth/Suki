---
title: API 调试台
description: Solar Network API 的交互式 OpenAPI 调试台
outline: false
sidebar: false
aside: false
pageClass: api-page
---

<ApiPlayground />

## 使用方法

1. 选择服务标签，或直接搜索路径。
2. 在令牌框中填入 Bearer 访问令牌。公开接口不需要令牌。
3. 填写路径与查询参数，按需修改自动生成的 JSON 请求体，然后点击 **发送请求**。

响应面板会显示状态码、耗时、响应头与响应体。请求会从你的浏览器直接发往 `https://api.solian.app`；本站已获得 CORS 许可。

你可以通过 [OAuth 设备流程](../developers/oauth.md) 获取令牌，或复用 Solian/SolWatt 的会话。

## 文档内容

| 项目 | 来源 |
|------|------|
| 路径与方法 | `internal/<service>` 中的 gin 路由注册 |
| 请求体 | `BindJSON` / `ShouldBindJSON` 的目标类型 |
| 响应体 | `httpx.OK`、`httpx.Created` 与 `c.JSON` 2xx 调用 |
| Schema | 带 `json` tag 的 Go 结构体 |
| 错误响应 | 共享的 `Error` schema 与错误码注册表 |

部分处理器会手写 map 或通过自定义 helper 绑定；这些操作会退化为通用对象。字段含义重要时，请查看对应的服务页面。

## 下载

- [OpenAPI JSON](/openapi.json) —— 同一份文档的机器可读版本
- [错误码](error-codes.md) —— 按类别列出的全部错误码

## 重新生成

规范由 Suki 仓库中的 `scripts/openapi-gen` 生成：

```bash
cd scripts/openapi-gen
go run . --lighthouse ../../../LightHouse \
  --out ../../docs/public/openapi.json
```

路由或模型变更后重新运行即可。调试台与下载链接都读取同一份 `docs/public/openapi.json`。
