# Suki

Suki is the Solsynth knowledge base: a static, bilingual (English + Simplified
Chinese) documentation site built with VitePress. It documents Solar Network
and its companion products, and ships an interactive API playground driven by a
generated OpenAPI document. There is no application backend in this repo.

## Commands

The package manager is **bun** (`packageManager: bun@1.4.3`). npm/yarn will not
reproduce the lockfile.

```bash
bun install          # dependencies
bun run dev          # dev server, http://localhost:5173 (runs gen-stats first)
bun run build        # production build into <repo>/.vitepress/dist
bun run preview      # serve the production build
bun run check        # alias for `bun run build`; there is no separate typecheck/lint
bun run stats        # regenerate docs/.vitepress/theme/data/stats.json
bun run format       # prettier --write over docs/**/*.{md,ts,vue,css}
```

`make install|dev|build|preview|check|clean` are thin wrappers around the same
scripts. There is no test suite, no CI workflow, and no formatter config file
(Prettier runs with defaults).

Build output goes to the **repository root** `.vitepress/dist`, not
`docs/.vitepress/dist`, because Cloudflare Pages consumes that path.

## Build pipeline

`bun run build` runs three steps:

1. `prebuild` → `scripts/gen-stats.mjs` reads `docs/public/openapi.json`, counts
   operations/services/paths and `.md` pages per locale, and writes
   `docs/.vitepress/theme/data/stats.json`.
2. `vitepress build docs`.
3. `postbuild` → `scripts/postbuild.mjs` copies every `page.html` to
   `page/index.html`, so MkDocs-era directory URLs keep working alongside
   VitePress clean URLs.

`stats.json` is tracked in git but regenerated on every `dev`/`build`. Expect
it to show up as a diff after running the site; commit it only when the
underlying content/API counts changed.

### Two VitePress configs

- `docs/.vitepress/config.ts` is the real config: locales, nav, head, canonical
  URLs, Markdown theme, sidebar wiring.
- `.vitepress/config.ts` at the repo root is a compatibility shim for hosts
  that autodetect `vitepress build` from the repository root. It spreads the
  real config, repoints `srcDir` to `docs`, and runs the postbuild copy from
  `buildEnd`. Do not add site configuration here.

## Repository layout

| Path | Contents |
|------|----------|
| `docs/en/`, `docs/zh/` | Documentation sources, one tree per locale |
| `docs/index.md` | Root page: `layout: false` + meta-refresh redirect to `/en/` |
| `docs/public/` | Files served at site root: fonts, brand assets, `openapi.json` |
| `docs/.vitepress/config.ts` | Locales, nav, head, canonical/OG injection |
| `docs/.vitepress/sidebar.ts` | Sidebar generated from the filesystem |
| `docs/.vitepress/theme/` | Custom theme, components, OpenAPI helpers, CSS |
| `scripts/gen-stats.mjs` | Prebuild stats generator |
| `scripts/postbuild.mjs` | Directory-style URL copies |
| `scripts/migrate-mkdocs.mjs` | One-off MkDocs → VitePress syntax migration |
| `scripts/openapi-gen/` | Go extractor that produces `openapi.json` |

## Content conventions

- **Locale parity is mandatory.** `docs/en/` and `docs/zh/` mirror each other
  exactly (same directories, same filenames). A new page needs both files.
- Every page starts with frontmatter `title:` (used as the sidebar label) and
  usually `description:`. The sidebar falls back to the first `#` heading, then
  the filename. The frontmatter `title` is not rendered as the page heading, so
  keep an explicit `# Heading`.
- Internal links are relative and include the `.md` extension, e.g.
  `[MaidCafe](maidcafe.md)` or `[Solar Network](../solar-network/index.md)`.
  VitePress rewrites them; `cleanUrls: true` handles the output.
- Full-width pages use `layout: page` plus a `pageClass`. The home page uses
  `pageClass: home-page` and `<HomeShowcase />`; the API playground uses
  `pageClass: api-page`, `navbar: false`, `sidebar: false`, and
  `footer: false`. The footer is hidden on any page with `footer: false`
  (checked in `Layout.vue`).
- `outline: false` is used on reference-style pages that would otherwise get a
  noisy table of contents (API reference, error codes).

## Sidebar generation

`docs/.vitepress/sidebar.ts` runs at config load and reads the filesystem, so
new files appear without registration. Ordering and grouping are implicit:

- Solar Network uses `SOLAR_GROUPS[locale]`, grouping top-level pages into
  labelled sections. Pages not listed there land under "More". Group labels
  come from `LABELS`, which must be updated for **both** `en` and `zh`.
- `solar-network/developers/` and `solar-network/apis/` use `DEVELOPER_ORDER`
  and `API_ORDER`.
- Product sections (solwatt, goatcraft, groovybox, maidkit, snya, standards)
  use `PRODUCT_ORDER`; unlisted files fall to the end, sorted by title.
- Sidebar titles are read from each file's frontmatter, so a wrong title shows
  up immediately in navigation.

Nav items, locale labels, search translations, and 404 copy live in
`docs/.vitepress/config.ts` per locale. Everything user-facing is duplicated
for `en` and `zh`; update both.

## API playground and OpenAPI

- `ApiPlayground.vue` fetches `/openapi.json` with `withBase()`, renders
  operations grouped by tag, builds example bodies via `lib/openapi.ts`
  (ref/allOf/oneOf resolution, examples), and sends live requests to the spec's
  server (`https://api.solian.app`). The bearer token is stored in
  `localStorage["suki.apiToken"]`.
- `docs/public/openapi.json` (~2.1 MB, committed) is the single source for the
  playground, the download link, the error-code page, and `gen-stats.mjs`.
  There is no per-locale copy.
- It is produced by the Go extractor in `scripts/openapi-gen/`, which needs
  sibling **LightHouse** and **LightBeam** checkouts (not part of this repo). It
  loads the service packages with `go/packages`, walks gin route registrations
  and Go types, and cannot be run from this repo alone:

  ```bash
  cd scripts/openapi-gen
  go run . --lighthouse ../../../LightHouse --lightbeam ../../../LightBeam --out ../../docs/public/openapi.json
  ```

  Flags: `--lighthouse` (default `../LightHouse`), `--lightbeam` (default
  `../LightBeam`), `--out` (default `openapi.json`), `--services` (default
  `stargate,sphere,messager,pulsar,filesystem,metoer,blade`),
  `--lightbeam-services` (default
  `valve,ideask,flywheel,persona,express,elecpostal`). DysonFS and the LightBeam
  child modules (Express, ElecPostal) are loaded with `GOWORK=off`; the
  LightBeam services use their Blade names as gateway prefixes, with `/postal`
  for ElecPostal.
- Treat `openapi.json` as generated output; hand-editing it will be overwritten
  on the next regeneration.

## Theme details

- The theme extends `vitepress/theme-without-fonts`, not the default theme:
  fonts are self-hosted via `@font-face` in `styles/tokens.css` and preloaded in
  `config.ts`. Switching to `vitepress/theme` would load a second copy.
- `index.ts` registers `<ApiPlayground>` and `<HomeShowcase>` globally, so they
  are usable in Markdown without imports, and installs page view transitions.
- `Layout.vue` wraps `DefaultTheme.Layout` and appends `SiteFooter`; it also
  provides the circular theme-toggle transition via `provide("toggle-appearance")`.
- `SchemaTree.vue`/`SchemaNode.vue` render OpenAPI schema trees; `lib/openapi.ts`
  is the shared resolution layer. Keep unknown shapes renderable (fall back to
  `any`) instead of throwing.
- Strings for custom components are inline `copy` objects keyed by locale
  (`en`/`zh`) inside the components themselves, separate from `config.ts`.

### Design constraints

The base palette is Solsynth amber (`#f98900` dark, `#a85400` light) as the
single signal colour on a near-neutral lavender-gray ramp; state colours appear
only for state. Product documentation sections override the primary tokens in
`styles/tokens.css` via `html[data-section="..."]` (see `theme/lib/sections.ts`):
Solar Network periwinkle, SolWatt amber, GroovyBox mauve, MaidKit teal, Snya
blossom pink and GoatCraft green. The landing page, Standards and unknown
routes keep the base amber. Keep both light and dark values contrast-checked
when adding or changing a section. Body text is Nunito, IBM Plex Mono is only
for machine-checkable strings and code, Noto Sans SC covers Chinese.

Surfaces are islands, not outlined boxes: depth is made with tone alone. The
desk is the page ground, the app bar and the sidebar sit directly on it (the
bar is not a card), the sheet is the reading surface (the doc column, the
footer, the playground stage), and a well is a recess inside a sheet (code
blocks, table rows, fields, the outline, the pager). On pages with a rail the
sheet and the footer bleed to the right edge of the screen and square off
that side; only the rail gutter and the left corners show the desk. No dividers, hairlines or
table rules: lists are bars with a 3px gutter, callouts and tables are tonal
blocks, and a selected row is a tinted block. VitePress's `--vp-c-divider` and
`--vp-c-border` resolve to `transparent` so stock chrome cannot draw edges;
new components should use `--surface-ground`, `--surface-sheet`,
`--surface-well`, `--surface-well-soft`, `--surface-raised`, `--surface-tint`
and `--field-fill*` rather than the raw `--color-base-*` steps.

Radii follow `--radius-chip: 12px`, `--radius-input: 16px`,
`--radius-card: 20px`, `--radius-sheet: 28px`.
Prose keeps a 46rem reading measure; the API playground is the one wide,
tool-like surface. Theme values are tokens in `styles/tokens.css` (`:root` for
light, `.dark` for dark), consumed by `base.css` and `chrome.css`.

## Deployment

Cloudflare Pages: build command `bun run build`, output directory
`.vitepress/dist`, root `/`. The autodetected `npx vitepress build` works through
the root shim and still runs the postbuild copy (via `buildEnd`), but it does
not regenerate the stats counters, so prefer `bun run build`.

## Gotchas

- Running `bun run build` is the only real validation; there are no tests or
  linter. A build failure usually means a broken Markdown link/component or a
  Vue template error.
- Commits in this repo use gitmoji prefixes (`:sparkles:`, `:art:`, `:memo:`).
- `docs/.vitepress/theme/data/stats.json` must exist for `HomeShowcase.vue` to
  compile; the `predev`/`prebuild` hooks create it. Importing the component in
  a context without those hooks requires running `bun run stats` first.
- The canonical/OG URLs are injected in `transformPageData` from the page's
  relative path; renaming or moving a page changes its canonical URL.
- `cleanUrls: true` plus the postbuild copy means both `/page` and `/page/`
  resolve in production, but only the generated `.html` exists before
  postbuild.
