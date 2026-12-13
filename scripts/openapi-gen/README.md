# OpenAPI generator

Builds the OpenAPI document used by the API playground in the Suki docs.

Neither the LightHouse nor the LightBeam fleet serves runtime Swagger. This
tool loads the service packages with `go/packages`, walks the gin route
registrations, resolves the handler functions through the type checker, and
extracts:

- every registered route (method + public gateway path)
- request schemas from `BindJSON` / `ShouldBindJSON` targets
- response schemas from `httpx.OK` / `httpx.Created` / `c.JSON` 2xx responses
- the error-code registry from `wellknownctl/errorcodes.go`

Schemas are derived from Go types with their `json` tags. Hand-built maps and
helpers the extractor cannot follow fall back to a generic object.

## Usage

```bash
cd scripts/openapi-gen
go run . \
  --lighthouse ../../../LightHouse \
  --lightbeam ../../../LightBeam \
  --out ../../docs/public/openapi.json
```

The playground and the download link both read the single file at
`docs/public/openapi.json`; there is no per-locale copy to keep in sync.

Options:

| Flag | Default | Meaning |
|------|---------|---------|
| `--lighthouse` | `../LightHouse` | Path to the LightHouse checkout |
| `--lightbeam` | `../LightBeam` | Path to the LightBeam checkout |
| `--out` | `openapi.json` | Output file |
| `--services` | all LightHouse services | Comma-separated LightHouse service list |
| `--lightbeam-services` | all LightBeam services | Comma-separated LightBeam service list |

DysonFS and the LightBeam child modules (Express, ElecPostal) are loaded with
`GOWORK=off` because their modules sit outside the parent workspace.

## LightBeam

Valve, Ideask, Flywheel, Persona, Express and ElecPostal are loaded from
`<lightbeam>/internal/<service>`. Their public paths use the Blade service name
as the gateway prefix (`/valve`, `/ideask`, `/flywheel`, `/persona`,
`/express`, `/postal`). Process-level routes such as `/health`, `/alive` and
`/api/modules` are filtered out.

## Caveats

- Routes registered with computed paths or variables are skipped.
- Request bodies bound through custom helpers are only found when the helper
  takes a `*gin.Context` and is reachable within three call levels.
- Response bodies built with `gin.H` are described as a generic object.
- The spec is regenerated manually; rerun it when routes or models change.
