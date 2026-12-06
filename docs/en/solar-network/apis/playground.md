---
title: API Playground
description: Interactive OpenAPI playground for the Solar Network API
outline: false
sidebar: false
aside: false
pageClass: api-page
---

<ApiPlayground />

## Using it

1. Pick a service tag or search for a path.
2. Paste a bearer access token into the token field. Public endpoints work without one.
3. Fill in path and query parameters, edit the generated JSON body if the route takes one, then press **Send request**.

The response panel shows the status, timing, headers and body. Requests are sent from your browser to `https://api.solian.app`; CORS is enabled for this documentation site.

You can get a token through the [OAuth device flow](../developers/oauth.md) or from the Solian/SolWatt session.

## What is described

| Item | Source |
|------|--------|
| Paths and methods | gin route registrations in `internal/<service>` |
| Request bodies | `BindJSON` / `ShouldBindJSON` targets |
| Response bodies | `httpx.OK`, `httpx.Created` and `c.JSON` 2xx calls |
| Schemas | Go structs with their `json` tags |
| Error responses | Shared `Error` schema plus the code registry |

Some handlers build maps by hand or bind through custom helpers; those operations fall back to a generic object. When a field matters, check the service page.

## Downloads

- [OpenAPI JSON](/openapi.json) — the same document as machine-readable JSON
- [Error codes](error-codes.md) — all registered error codes by category

## Regenerating

The spec is produced by `scripts/openapi-gen` in the Suki repository:

```bash
cd scripts/openapi-gen
go run . --lighthouse ../../../LightHouse \
  --out ../../docs/public/openapi.json
```

Rerun it after route or model changes. The playground and the download link both read the same `docs/public/openapi.json`.
