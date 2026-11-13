---
name: Sports
description: The federation's start list for championships, teams and players.
colors:
  ground: "#f3eee3"
  paper: "#fcf8ef"
  ink: "#191b17"
  muted-ink: "#6a6b60"
  hairline: "#d8cfbf"
  fill: "#e8e0d1"
  brand: "#a8432f"
  bar: "#191b17"
  bar-foreground: "#f3eee3"
  lane: "#e7c247"
  field: "#24503c"
  signal-red: "oklch(0.52 0.2 27.325)"
  signal-green: "oklch(0.508 0.118 165.612)"
  signal-amber: "oklch(0.66 0.17 80)"
typography:
  display:
    fontFamily: "Barlow Condensed, Barlow, ui-sans-serif, sans-serif"
    fontSize: "3rem"
    fontWeight: 700
    lineHeight: 0.92
    letterSpacing: "0.01em"
  title:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.4
  body:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.45
  label:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.625rem"
    fontWeight: 600
    lineHeight: 1
    letterSpacing: "0.1em"
  meta:
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "0.6875rem"
    fontWeight: 400
  compact:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
  small:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
  micro:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.5625rem"
    fontWeight: 600
  tiny:
    fontFamily: "Barlow, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.5rem"
    fontWeight: 600
  tag:
    fontFamily: "Barlow Condensed, Barlow, ui-sans-serif, sans-serif"
    fontSize: "0.78rem"
    fontWeight: 700
  brand:
    fontFamily: "Barlow Condensed, Barlow, ui-sans-serif, sans-serif"
    fontSize: "1.35rem"
    fontWeight: 700
rounded:
  panel: "2px"
  control: "2px"
  tag: "1px"
  brand: "3px"
  avatar: "999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "20px"
  2xl: "24px"
  3xl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.ground}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 13px"
  button-primary-hover:
    backgroundColor: "{colors.brand}"
    textColor: "#ffffff"
  button-outline:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 13px"
  input:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 10px"
  tag:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.meta}"
    rounded: "{rounded.tag}"
    height: "26px"
    padding: "0 5px"
  panel:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.panel}"
    padding: "16px"
  nav-active:
    textColor: "{colors.ground}"
    typography: "{typography.body}"
    underline: "{colors.lane}"
---

# Design System: Sports — Dorsal

## Overview

**Creative North Star: "The Federation's Start List"**

The registry is read like a start list: every row has a place, every record has a
tag, and the page tells you who is in the competition and what needs a decision.
The surface is warm chalk paper with near-black ink, a deep track red for the
federation's mark, and a single lane yellow for the live/active edge. A deep
green "pizarra" carries the handful of things that need attention. It is calmer
than a scoreboard and more alive than a spreadsheet.

The name Dorsal is the record tag, not a fabricated jersey number. A player is
tagged with initials; a championship or team with a square icon tag; a machine
value with monospace. Nothing invents a number the API does not own.

**Key Characteristics:**

- Chalk ground `#f3eee3`, paper panels `#fcf8ef`, 1px `#d8cfbf` hairlines.
- Near-black top bar with a 4px track-red rule; five destinations and no second
  navigation tier.
- Barlow Condensed displays and Barlow reading text; monospace only for codes,
  dates, IDs and counts.
- Square 2px panels and controls; 1px tag borders; no glass, no capsules, no
  gradient.
- Track red is shell identity and the brand mark; lane yellow is focus, active
  nav and selection; field green is reserved for the attention pizarra.
- Tables are dense, numeric and aligned; the row is the main surface, not a
  card.
- Forms open in a right sheet, validate with zod and keep the API error in place.

## Colors

### Primary

- **Ink** (`#191b17`): headings, primary buttons, table text, focus outline. It
  is the structural colour, not a background wash.
- **Bar** (`#191b17`, `#0b0c0a` in dark): the top bar, bottom tabs and
  scoreboard; its foreground is chalk in both themes.
- **Chalk** (`#f3eee3`): the page ground behind every panel.
- **Paper** (`#fcf8ef`): panels, tables, sheets, popovers.

### Secondary

- **Track Red** (`#a8432f`): the 4px rule under the top bar, the brand tile and
  the bar fill in the roster chart. It reaches 4.9:1 against chalk for large
  graphics and never carries small body text.
- **Lane Yellow** (`#e7c247`): the active nav underline, the hover edge of a
  row, focus in dark mode, and the live signal in the pizarra. It is a mark,
  never a background for prose.
- **Field Green** (`#24503c`): the pizarra only. It is the one committed colour
  field; do not spread it across ordinary panels.

### Neutral

- **Muted Ink** (`#6a6b60`): descriptions, hints, labels, secondary table cells.
- **Hairline** (`#d8cfbf`): every panel edge and table divider, always 1px.
- **Fill** (`#e8e0d1`): table headers, hover rows, disabled surfaces, input
  ground.

### Signals

- **Signal Red** (`#b23a2a`): errors, destructive actions, a championship with
  no competitions.
- **Signal Green** (`#2f6b4f`): an active record, a healthy service.
- **Signal Amber** (`#9a6a1c`): a degraded state. It is rare; a healthy system
  has no amber.

### Named Rules

**The One Field Rule.** Field green is the pizarra and nothing else. If a second
panel turns green, the pizarra stops meaning "look here first".

**The Lane-Is-Action Rule.** Lane yellow marks focus, the active tab and a row
under the pointer. It never fills a card or writes a sentence.

**The Signal Rule.** Red, amber and green each carry exactly one meaning across
the product. A status stamp is a bordered tag, not a solid block.

## Typography

**Display Font:** Barlow Condensed (600/700).
**Body Font:** Barlow (400/500/600/700).
**Mono Font:** the platform monospace stack for machine values.

**Character:** A sports programme, not a poster: the condensed face gives the
page its public voice at title size, while Barlow keeps the working text plain
and readable. Display is uppercase and tightly tracked; body is sentence case.

### Hierarchy

- **Display** (700, 3rem/48px, line-height 0.92, uppercase): page titles only.
- **Section** (700, 1.25rem/20px, uppercase): group headings in the registry
  hub and pizarra.
- **Title** (600, 1rem/16px): panel titles, row names, dialog titles.
- **Body** (400, 0.875rem/14px, line-height 1.45): table cells, descriptions,
  form values.
- **Label** (600, 0.625rem/10px, tracking 0.1em, uppercase): table headers,
  field labels, panel eyebrows.
- **Meta** (400, 0.6875rem/11px, mono): codes, dates, counts, identifiers.
- **Compact** (400, 0.8125rem/13px): table titles and dense row text.
- **Small** (400, 0.75rem/12px): secondary lines and panel hints.
- **Micro** (600, 0.5625rem/9px): status stamps and table eyebrows.
- **Tiny** (600, 0.5rem/8px): the brand subline only.
- **Tag** (700, 0.78rem/12.5px, condensed): the square record tag.
- **Brand** (700, 1.35rem, condensed): the wordmark.

### Named Rules

**The Barlow Rule.** One family pair carries the product. A third family is a
redesign.

**The Mono-Is-Machine Rule.** Monospace marks a value a machine owns: a code, a
date, an id, a count. Never use it to make a sentence look technical.

## Layout

The top bar is 64px of ink with a 4px track-red rule: the brand tile and
wordmark on the left, five destinations (Resumen, Campeonatos, Equipos,
Jugadores, Registro) in the middle, and the season link, theme toggle and
account menu on the right. There is no sidebar, rail or breadcrumb bar. Below
`md` the destinations become five bottom tabs; the bar keeps the brand and the
account actions.

The content column is capped at 1360px with 16px gutters on phones and 32px from
`md`. Pages stack 20–24px apart. The page header is fixed: optional back link,
condensed title, a square tag for the record or season, a 64ch description, and
actions aligned to the end. A 2px ink rule closes the header.

The dashboard uses a 12-column field: a wide start list, a 300px pizarra and
supporting panels. The lists use the full width. Detail pages use a main column
and a 300px fiche. On phones everything stacks; tables drop secondary columns
instead of compressing them.

**The One Frame Rule.** The page is the frame; do not add a second inset, a
floating window or a decorative border.

**The 64ch Rule.** Explanatory copy stays under 64 characters per line.

## Elevation & Depth

Depth is drawn with rules, not shadows. Panels sit flat on the chalk ground with
a 1px hairline; sheets and popovers are the only surfaces that lift, because
they are portalled over the page. The ink top bar is the heaviest block; the
green pizarra is the second.

### Shadow Vocabulary

- **Sheet** (`0 18px 40px -28px rgb(0 0 0 / 0.45)`): dialogs, sheets, menus. The same value is the only shadow in the system.
- **None:** cards, tables, the pizarra and every in-page panel. A drop shadow on
  a flat panel is a glass habit.

## Shapes

Two shapes and one exception. Panels, inputs and buttons are 2px; tags, table
headers and status stamps are 1px; avatars are circles. The brand tile is 3px.
Borders are always 1px, except the 2px header rule, the 4px top-bar rule and the
2px selected-row edge.

**The Square Rule.** If it holds a record or an action, it is square. If it is a
person, it may be a circle. Nothing is a capsule.

## Components

### Buttons

- **Primary:** ink ground, chalk text; hover turns track red. 32px tall, 13px
  padding, 12.5px semibold, 7px gap to a 16px icon.
- **Outline:** paper ground with a 1px hairline; hover darkens the border.
- **Ghost:** muted ink, fill on hover.
- **Destructive:** signal-red tint, full-strength red text.
- **Sizes:** `sm` 28px, default 32px, icon 32px.

### Tags / Stamps

- **Record tag:** square 32px, 1px hairline, icon or initials. The bib class is
  a typed tag for titles; it never invents a number.
- **Status stamp:** 1px border, 9px mono uppercase, tinted ground at 10%. It
  always names the state in words: `con comps.`, `vacío`, `activa`,
  `sin afiliación`.

### Panels / Tables

- **Panel:** paper, 1px hairline, 2px radius, 16px padding in the body.
- **Table header:** fill ground, 32px, 10px uppercase labels, 1px divider.
- **Row:** 52px, 13px text, 1px divider; hover fills and puts a 3px lane edge on
  the first cell.
- **Numbers:** right-aligned, tabular, mono at 11–12px.
- **Empty:** dashed panel, condensed title, one line of explanation and the one
  action that resolves it.

### Inputs / Fields

- **Style:** 32px, 1px hairline, paper ground, 2px radius.
- **Focus:** 2px ink outline at 1px offset; dark mode uses lane yellow.
- **Error:** signal-red border and a red 11.5px message with `role="alert"`.
- **Labels:** 10px uppercase; hints 11.5px muted.

### Sheets (forms)

- **Style:** right side, full height, paper body, ink header with a 4px track-red
  rule, 480px wide on desktop and full width on phones.
- **Footer:** fixed, with Cancelar on the left and the primary action on the
  right; the primary shows a spinner while pending.
- **Behavior:** zod validation, the first invalid field receives focus, the API
  error stays in the body, and success closes the sheet and raises a toast.

### Pizarra (signature)

A deep field-green panel with a 1px lighter dashed rule between items. Each item
is a count in lane yellow, a white title, a muted explanation and an arrow. It
is the only green surface and the only place where a count may be large.

### Record Image (new)

A square record image, 32px in lists, 72–96px in a detail header, with a 1px
hairline and a 2px radius. Athlete photos and team crests come from a signed URL;
when there is no image or it fails, the same square shows initials (player) or
the shirt icon (team) on the fill ground. Photos use `object-cover`; crests use
`object-contain` so the whole shield survives. The image is never a circle:
people are identified by their record tag, not an avatar bubble.

### Media Upload Sheet (new)

The same right sheet as every form. A 208px square preview sits above a native
file picker styled as an outline button; the footer is Cancelar + Subir foto or
Subir escudo. JPEG, PNG and WebP up to 10 MB, validated with zod before the API
signs the direct upload. The browser then crops (photo, 384×512) or fits (crest, 512×512) to a WebP, so
the stored file is tens of kilobytes instead of megabytes. The body explains the
normalization and that the file goes straight to private storage, never through
the API.

### Page Header (signature)

Back link, condensed title with a square tag, 64ch description, actions on the
right, 2px ink rule below. The title wraps rather than truncating; on phones the
actions drop to their own row.

### System States

- **Loading:** skeletons keep the panel rhythm; rows keep 52px.
- **Errors:** red alert in place, with the API message and code; 403 reads "No
  tienes acceso" in place.
- **Empty:** dashed panel with one action.
- **Toasts:** bottom right, ink ground (field green on success), 4px lane edge,
  title plus the next step.

## Do's and Don'ts

### Do

- **Do** keep the chalk ground, paper panels and 1px hairlines.
- **Do** use the condensed face for page titles and section headings only.
- **Do** use lane yellow for focus, the active nav and the selected row.
- **Do** put every create/edit form in a right sheet.
- **Do** keep the status in words; a tinted border is enough.
- **Do** show the API error and its code rather than a generic failure.
- **Do** honour `prefers-reduced-motion` by dropping movement and keeping
  colour.
- **Do** keep tables dense; drop secondary columns on phones instead of
  shrinking the primary one.

### Don't

- **Don't** add glass, blur, gradients or capsule controls; they belong to the
  discarded world.
- **Don't** turn the pizarra green into a second accent across the page.
- **Don't** invent jersey numbers, competition standings or metrics the API
  does not own.
- **Don't** use Lucide; icons are Hugeicons at 16px, 2px stroke.
- **Don't** add a labelled sidebar, a rail or a second navigation tier.
- **Don't** put large numbers in four equal cards; use the scoreboard strip or
  the pizarra, where the number has a job.
- **Don't** hide a `403` by removing navigation; render it in place.
- **Don't** add a colour without defining it in both themes.
