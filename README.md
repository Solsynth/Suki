# Suki

Suki is the Solsynth knowledge base: product guides, developer documentation
and the Solar Network API reference. It is built with
[VitePress](https://vitepress.dev/) and uses the same design language as the
Solarpass console (`LightHouse/internal/stargate/web`) and
[solsynth.dev](https://solsynth.dev).

## Run it

```bash
bun install
bun run dev        # http://localhost:5173
bun run build      # production build in .vitepress/dist
bun run preview    # serve the production build
```

`bun run build` runs three steps: generate the size counters used by the home
page, build with VitePress, then copy every page to a directory-style
`page/index.html` so both `/page` and the old MkDocs `/page/` URLs resolve.

The root `.vitepress/` directory is a small compatibility shim for hosts that
autodetect `npx vitepress build` from the repository root (Cloudflare Pages does
this). It points VitePress at `docs/` and runs the directory-copy step too.

## Deploying

For Cloudflare Pages, use:

| Setting | Value |
|---------|-------|
| Build command | `bun run build` |
| Build output directory | `.vitepress/dist` |
| Root directory | `/` |

The autodetected `npx vitepress build` command also works through the root
shim, but `bun run build` additionally refreshes the home-page counters and the
OpenAPI-derived stats.

## Layout

| Path | What lives there |
|------|------------------|
| `docs/en/` | English sources |
| `docs/zh/` | Simplified Chinese sources |
| `docs/public/openapi.json` | The generated OpenAPI document, served at `/openapi.json` |
| `docs/public/fonts/` | Nunito, IBM Plex Mono and Noto Sans SC |
| `docs/.vitepress/config.ts` | Locales, nav, search, head, canonical URLs |
| `docs/.vitepress/sidebar.ts` | Sidebar generated from the filesystem |
| `docs/.vitepress/theme/` | Custom VitePress theme, design tokens and components |
| `scripts/openapi-gen/` | The Go extractor that produces `openapi.json` |

## Adding a page

1. Create the English page under `docs/en/<product>/` and the Chinese page at
   the same path under `docs/zh/<product>/`.
2. Give both files a frontmatter `title`, an optional `description`, and a
   leading `#` heading. VitePress does not render the frontmatter title as the
   page heading.
3. The sidebar picks up new files automatically. The Solar Network section
   groups pages into categories in `docs/.vitepress/sidebar.ts`; a page that is
   not listed there appears under "More".

## API playground

`docs/en/solar-network/apis/playground.md` and its Chinese counterpart render
the `ApiPlayground` component. It loads `/openapi.json` in the browser, resolves
the Go-derived schemas, and sends requests to `https://api.solian.app` with a
token supplied by the reader.

Regenerate the document after route or model changes:

```bash
cd scripts/openapi-gen
go run . --lighthouse ../../../LightHouse --out ../../docs/public/openapi.json
```

Then rebuild. The playground, the download link and the error-code page all
read the same file.

## Design notes

- Palette: Solsynth amber (`#f98900` dark, `#a85400` light) on the
  near-neutral lavender-gray ramp from the Solarpass console, with a per-product
  primary accent on each product's documentation section (defined in
  `docs/.vitepress/theme/styles/tokens.css` and mapped in
  `docs/.vitepress/theme/lib/sections.ts`). State colours appear only for state.
- Type: Nunito for everything, IBM Plex Mono only for machine-checkable strings
  and code, Noto Sans SC for Chinese.
- Surfaces are tonal plates, not outlined cards. Radii follow the Solsynth
  scale: chip 12, field 16, card 20, sheet 28.
- The API playground is the one wide, tool-like surface; document prose keeps a
  46rem reading measure.
