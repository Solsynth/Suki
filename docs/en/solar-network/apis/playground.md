---
title: API Playground
description: Interactive Swagger UI for the Solar Network API
hide:
  - toc
---

This playground is generated from the LightHouse route registrations. It covers every route the extractor can resolve, with request and response schemas derived from the Go types.

<swagger-ui src="openapi.json"/>

## Using it

1. Click **Authorize** and paste a bearer access token.
2. Pick a service tag, choose an operation and press **Try it out**.
3. The request is sent to `https://api.solian.app` from your browser. CORS is enabled for this documentation site.

You can get a token through the [OAuth device flow](../developers/oauth.md) or from the Solian/SolWatt session. Public endpoints work without a token.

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

- [OpenAPI JSON](openapi.json) — the same document as machine-readable JSON
- [Error codes](error-codes.md) — all registered error codes by category

## Regenerating

The spec is produced by `scripts/openapi-gen` in the Suki repository:

```bash
cd scripts/openapi-gen
go run . --lighthouse ../../../LightHouse \
  --out ../../docs/en/solar-network/apis/openapi.json
```

Rerun it after route or model changes, then copy the file to the other language directory.
