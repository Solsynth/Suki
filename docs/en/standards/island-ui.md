---
title: Island UI
description: The surface model shared by Solsynth interfaces — a desk, a sheet and tonal wells, with no dividers.
---

# Island UI

Island UI is how Solsynth builds interface surfaces. Depth is made with
tone, not with lines: every region is a toned block laid on another, and
the eye reads hierarchy from the step between them. Nothing draws an edge
unless it is interactive.

The model has three depths. Everything else is a variation of them.

## The model

| Depth | Token              | Role                                                                                |
| ----- | ------------------ | ----------------------------------------------------------------------------------- |
| Desk  | `--surface-ground` | The page itself. The app bar and the rail sit directly on it.                       |
| Sheet | `--surface-sheet`  | The working surface: the reading column, a footer, the stage of a tool.             |
| Well  | `--surface-well`   | A recess cut into a sheet: code blocks, table rows, fields, the outline, the pager. |

Two more tones refine a sheet:

- `--surface-well-soft` is a shallow well for grouped content and quiet
  blocks: panels inside a sheet, search results, the outline plate.
- `--surface-raised` is a block laid above the sheet, for menus, cards and
  panels that should read as objects. It always has a hover step,
  `--surface-raised-hover`.
- `--surface-tint` mixes the signal colour into a sheet for the one block
  on screen that should be noticed. It is not decoration.

Depth reads in one direction per scheme. In daylight the tones step down
into the page: the desk is the most saturated and a well is the darkest.
In the dark they step up towards the light: the desk is the darkest and a
well is the lightest. Both themes are the same ramp, not an inversion.

## The shell

The app bar and the rail share the desk; only the working area is a sheet.

```text:no-line-numbers
┌────────────────────────────────────────────────────────────────┐
│ desk · app bar: lockup | search | actions | account            │
├───────────────┬────────────────────────────────────────────────┤
│ desk · rail   │ sheet · content, rounded on the left           │
│               │   well · code, table rows, fields              │
│               │   raised · panels, menus                       │
└───────────────┴────────────────────────────────────────────────┘
```

- The app bar is not a card. It has no fill of its own beyond the desk,
  no radius and no shadow. When it becomes fixed and content scrolls
  underneath, a blurred, ground-toned film fades out below it, so the
  sheet dissolves into the bar instead of being cut by a hard seam.
- The sheet is rounded on the corners that meet the desk. On a page with
  a rail, the sheet and the footer run to the right edge of the screen
  and square off that side, so the viewport ends the page, not a gutter.
- The rail is desk-toned. Its items are bars with a 12px corner and a
  gutter, not a column of links on a ruled list.
- Content stays left-aligned and keeps a reading measure near 46rem.
  Tools may take the full width.

## Choosing a surface

- Step one tone per nesting level. A panel inside a sheet is raised or a
  soft well; a field inside that panel can be a well again, but a third
  nested card usually means the grouping is wrong.
- Hover steps a block one tone in the same direction as the theme. It
  does not lift, scale or shift it. Press may sink or scale by less than
  a percent; that is feedback, not decoration.
- Focus is a 2px inset ring in the signal colour, never a border, so the
  layout does not move and the block does not change size.
- Selection is a tint of the signal mixed into the current surface at
  12–18%. Never introduce a second hue for selection.
- Shadow is reserved for things that float above the whole shell: menus,
  dialogs, the search field. A block on the sheet gets tone, not shadow.

## Blocks, not lines

No dividers, hairlines or table rules.

- Lists are bars: each row carries its own corner and the rows sit 3px
  apart. A hovered row steps one tone; a selected row is a tinted block,
  not an outlined one.
- Tables are ledgers: the header is a caption without a rule, every body
  row is a tonal bar with a 3px gutter, and cells never draw borders.
- Callouts are tinted plates, with the state hue mixed into a well. They
  have no stripe and no left bar.
- Code blocks, fields, the outline and the pager are wells.
- A horizontal rule is not a device. If two sections need more air, add
  space; if they need boundaries, they are separate blocks.
- Markdown tables, custom blocks and code fences inherit these rules
  from the theme. Do not reintroduce a border locally to "fix" them.

## Signal and state

- The brand colour is the only decorative hue. It marks the active item,
  the selected row, focus and the primary action.
- State colours (`info`, `success`, `warning`, `error`) appear only when
  the state is real: a completed transfer, a quota warning, a failure.
  Use them as a tint or as text inside a tinted chip, never as a second
  palette.
- Surfaces carry all structure. If a block needs to stand out, raise its
  tone or tint it with the signal; do not reach for a new colour.

## Type and shape

- Nunito is the interface voice. IBM Plex Mono is for machine strings
  only: paths, hashes, identifiers, secrets. Noto Sans SC carries Chinese.
- Labels are sentence case. Do not use tracked-out uppercase eyebrows or
  letter-spaced table headers.
- Use one radius family: chip 12px, input and control 16px, card 20px,
  sheet and dialog 28px. Controls are rectangles with a corner; capsules
  are for chips and the locale switch. Because a card is the primary
  object, its 20px corner is the dominant shape signal.

## Implementing it

- Define the ladder as tokens, not as ad-hoc colours: `--surface-ground`,
  `--surface-sheet`, `--surface-well`, `--surface-well-soft`,
  `--surface-raised`, `--surface-tint`, and the `--field-fill*` states.
  Name them by role so a component asks for "a well", not for `base-300`.
- Resolve the framework's stock dividers to `transparent` instead of
  overriding each component. In Suki, `--vp-c-divider` and `--vp-c-border`
  are transparent, and every component that needs an edge sets it
  explicitly.
- Keep one set of values per theme and let both themes derive from the
  same ramp. A flipped dark theme reads as a different product.
- Check the result at the edges: a sheet that bleeds should end at the
  viewport; a fixed bar should fade, not cut; a focus ring should not
  move anything.
- Tone steps must stay distinguishable in both themes. Do not rely on a
  step that only holds up on one display.
- Respect `prefers-reduced-motion`. The interface should never need
  motion to explain itself.

## Applying the standard

Suki, the knowledge base you are reading, is the reference implementation.
Its theme tokens live in `docs/.vitepress/theme/styles/tokens.css`; the
shell, prose and chrome rules are in `base.css` and `chrome.css`. The same
names and steps should appear in any new Solsynth surface, whether it is a
VitePress site, a Vue console or a native client.
