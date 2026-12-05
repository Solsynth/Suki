---
title: API 调试台
description: Solar Network API 的交互式 Swagger UI
hide:
  - toc
---

本调试台由 LightHouse 的路由注册生成，覆盖提取器能够解析的所有路由，并根据 Go 类型生成请求与响应 schema。

<swagger-ui src="openapi.json"/>

## 使用方法

1. 点击 **Authorize**，填入 Bearer 访问令牌。
2. 选择服务标签与接口，点击 **Try it out**。
3. 请求会从浏览器发送到 `https://api.solian.app`。本站已启用 CORS。

可以通过 [OAuth 设备码流程](../developers/oauth.md) 或 Solian/SolWatt 会话获取令牌。公开接口无需令牌。

## 描述范围

| 内容 | 来源 |
|------|------|
| 路径与方法 | `internal/<服务>` 中的 gin 路由注册 |
| 请求体 | `BindJSON` / `ShouldBindJSON` 的目标类型 |
| 响应体 | `httpx.OK`、`httpx.Created` 与 `c.JSON` 2xx 调用 |
| Schema | 带 `json` 标签的 Go 结构体 |
| 错误响应 | 共享的 `Error` schema 与错误码注册表 |

部分处理器手工构造 map，或通过自定义辅助函数绑定参数；这些接口会回退为通用对象。字段含义以服务页面为准。

## 下载

- [OpenAPI JSON](openapi.json) —— 同一份文档的机器可读版本
- [错误码](error-codes.md) —— 按分类列出的全部错误码

## 重新生成

该文档由 Suki 仓库中的 `scripts/openapi-gen` 生成：

```bash
cd scripts/openapi-gen
go run . --lighthouse ../../../LightHouse \
  --out ../../docs/en/solar-network/apis/openapi.json
```

路由或模型变化后重新运行，再把文件复制到另一种语言的目录。
