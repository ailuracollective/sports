---
name: Sports
description: The federation office for a canonical sports catalog.
colors:
  ink: "oklch(0.145 0 0)"
  graphite: "oklch(0.205 0 0)"
  chalk: "oklch(0.985 0 0)"
  paper: "oklch(1 0 0)"
  mist: "oklch(0.97 0 0)"
  ash: "oklch(0.922 0 0)"
  slate: "oklch(0.556 0 0)"
  rule: "oklch(0.708 0 0)"
  signal-red: "oklch(0.577 0.245 27.325)"
  signal-green: "oklch(0.508 0.118 165.612)"
typography:
  display:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 600
    lineHeight: 1.33
    letterSpacing: "-0.025em"
  title:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 500
    lineHeight: 1.5
  body:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
  label:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1
  meta:
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "0.75rem"
    fontWeight: 400
rounded:
  sm: "6px"
  md: "8px"
  lg: "10px"
  xl: "14px"
  2xl: "18px"
  3xl: "22px"
  4xl: "26px"
spacing:
  xs: "6px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "20px"
  2xl: "24px"
  3xl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.graphite}"
    textColor: "{colors.chalk}"
    typography: "{typography.body}"
    rounded: "{rounded.2xl}"
    height: "32px"
    padding: "0 12px"
  button-primary-hover:
    backgroundColor: "oklch(0.205 0 0 / 0.8)"
  button-outline:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.2xl}"
    height: "32px"
    padding: "0 12px"
  input:
    backgroundColor: "oklch(0.922 0 0 / 0.5)"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.2xl}"
    height: "32px"
    padding: "0 10px"
  badge-secondary:
    backgroundColor: "{colors.mist}"
    textColor: "{colors.graphite}"
    typography: "{typography.meta}"
    rounded: "{rounded.2xl}"
    height: "20px"
    padding: "0 8px"
  card:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.4xl}"
    padding: "20px"
  sidebar-item:
    backgroundColor: "transparent"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.xl}"
    height: "32px"
    padding: "0 12px"
  table-row:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
---

# Design System: Sports

## Overview

**Creative North Star: "The Federation Office"**

The interface is the federation's back office in software form: a place where
staff keep one official record, so the surfaces are quiet, the rows are
scannable, and the status of a thing is always explicit. The office is the
subject; the manner is modern administrative SaaS — friendly, soft-edged and
polished, never a printed official form. The confirmed rejection is the
bureaucratic document treatment: no boxed sections, no rubber-stamp chrome, no
letterhead ceremony. The catalog is already the ceremony.

Everything sits at one height, in one graphite palette, behind one 16rem sidebar,
and every screen follows the same order: a page title with its mono identifier,
a 65ch description, the actions, then the panel holding the record. Density stays
compact (32px controls, 40px table headers) because a catalog is read in rows,
not in cards. Spanish is the voice of every label, button and error.

**Key Characteristics:**
- One graphite family for chrome; red and green only as signals.
- Flat, ringed surfaces: `shadow-sm` plus a 1px `ring-foreground/5`.
- Two radius families: 18px controls, 24px panels.
- Inter Variable for everything; monospace reserved for codes, IDs and counts.
- Compact, row-first pages with a 1280px content column.
- Spanish copy, explained errors, and `403` shown rather than hidden.
- Hugeicons at 16px with a 2px stroke, never Lucide.

## Colors

A near-achromatic registry: ink on paper, with exactly two chromatic voices kept
in reserve for state.

### Primary
- **Graphite** (`oklch(0.205 0 0)`): the primary button, the active selection
  background, the avatar initial, the wordmark. It is the ink the office signs
  with — never a decorative accent.

### Neutral
- **Ink** (`oklch(0.145 0 0)`): body text, headings, table cell text.
- **Positive Ink** (`oklch(0.985 0 0)`): text and icons on graphite, and the
  sidebar ground.
- **Paper** (`oklch(1 0 0)`): page background, card and popover ground.
- **Mist** (`oklch(0.97 0 0)`): secondary and muted fills, hover rows, the
  "Activa" badge, tooltips' resting ground.
- **Ash** (`oklch(0.922 0 0)`): borders, dividers, and the 50%-opacity fill
  behind inputs and textareas.
- **Slate** (`oklch(0.556 0 0)`): descriptions, hints, meta text, inactive
  labels — the second voice, never for content the user must read first.
- **Rule** (`oklch(0.708 0 0)`): focus rings, drawn as a 3px ring at 30%.

### Signals
- **Signal Red** (`oklch(0.577 0.245 27.325)`): errors, destructive actions,
  invalid fields, the API-unavailable dot. Applied as a 10% background with full
  strength text, never as a solid red button.
- **Signal Green** (`oklch(0.508 0.118 165.612)`): one job only — the 8px health
  dot that says the API is reachable.

### Named Rules
**The Graphite Neutral Rule.** Every chrome colour is achromatic (chroma 0).
Chromatic colour enters only through a signal token; a new accent hue is a
system change, not a page decision.

**The Two Signals Rule.** Red means something failed or will be destroyed;
green means something is reachable. Neither is ever decoration, illustration or
category colour.

## Typography

**Display Font:** Inter Variable (with ui-sans-serif, system-ui)
**Body Font:** Inter Variable (same stack)
**Label/Mono Font:** the platform monospace stack for codes, identifiers and
counts.

**Character:** One neutral grotesque, tightly tracked at the top and plain at
the reading size. The hierarchy is carried by size and weight, not by a second
family; monospace is a semantic marker for machine values, not a mood.

### Hierarchy
- **Display** (600, 1.5rem/24px, line-height 1.33, tracking -0.025em): the page
  `h1` only — "Disciplinas", "Resumen", "Roles".
- **Title** (500, 1rem/16px): card titles, the product wordmark, dialog titles.
- **Body** (400, 0.875rem/14px, line-height 1.43): table cells, descriptions,
  form values, navigation. Descriptions cap at 65ch and use `text-pretty`.
- **Label** (500, 0.875rem/14px): form labels, table headers, buttons, badges'
  text at 12px.
- **Meta** (400, 0.75rem/12px, monospace): codes (`code`), IDs, counts, the
  breadcrumb's current page on detail screens, the row meta next to an `h1`.

### Named Rules
**The Inter-Only Rule.** One family carries the whole product. Weight and size
create hierarchy; adding a second display face is a redesign.

**The Mono-Is-Data Rule.** Monospace appears only where the value is machine
data — codes, identifiers, counts — and never for emphasis or ornament.

## Layout

A fixed 16rem sidebar (18rem when it becomes a mobile drawer, 3rem collapsed)
holds the wordmark, the primary "Nuevo reglamento" action, grouped navigation
and the account menu. The content column beside it starts with a sticky 56px
header carrying the sidebar trigger and a `Sports / Section` breadcrumb.

Page content lives in a single column, `max-w-7xl` (1280px), with 16px gutters
that grow to 32px from `lg` (1024px) and 24px vertical padding that grows to
32px. Every page is a vertical stack of 24px gaps — 32px on the overview, where
the session card is separated from the catalog links.

The page header is fixed in shape: optional back link, then `h1` with its mono
meta on the same baseline, a 65ch description, and actions right-aligned and
wrapping only when they must. Forms stack fields 16px apart with 6px between a
label, its control and its hint; panels use 20px internal padding (16px for
`size="sm"` cards).

Breakpoints follow the shell: below `md` (768px) the sidebar becomes a sheet and
the header trigger does the navigation work; from `lg` (1024px) the column takes
its wide gutters. Tables scroll horizontally inside their own panel rather than
compressing columns.

**The 7xl Rule.** Content never exceeds 1280px. Wide monitors get margin, not
more columns.

**The 65ch Rule.** Explanatory copy is capped at 65 characters per line. Data
rows may run wider; prose may not.

## Elevation & Depth

Flat at one height. Panels are paper with a `shadow-sm` and a 1px
`ring-foreground/5` (10% in dark); nothing stacks, and tone — not shadow depth —
separates a panel from the page. Popovers and dialogs are the exception: they
leave the plane on `shadow-xl` and a 1px ring, with a 100ms fade-and-zoom from
95%.

### Shadow Vocabulary
- **Panel rest** (`box-shadow: 0 1px 3px 0 rgb(0 0 0 / 0.1), 0 1px 2px -1px rgb(0 0 0 / 0.1)`):
  cards, tables, alerts, the empty state.
- **Overlay** (`box-shadow: 0 20px 25px -5px rgb(0 0 0 / 0.1), 0 8px 10px -6px rgb(0 0 0 / 0.1)`):
  dialogs and menus, always with a ring.

### Named Rules
**The One Height Rule.** A surface is flat until it floats over the page.
Panels never lift on hover, and no nested card invents a second shadow level.

## Shapes

Two radius families, no others. Controls — buttons, inputs, textareas, badges,
alerts — take the 18px `rounded-2xl`, which reads as a soft pill at 32px height.
Panels — cards, tables, dialogs, permission lists — take `rounded-4xl` clamped to
24px. Sidebar rows and avatars sit between them at 14px; the empty state is 22px
with a dashed 1px outline. Borders are always 1px; a control's border is
transparent until focus, and pressing a button moves it down exactly 1px.

**The Two-Radius Rule.** 18px for anything you press or type into, 24px for
anything that holds a record. A third radius is a bug, not a nuance.

## Components

### Buttons
- **Shape:** soft pill, 18px radius, 32px tall (`h-8`), 12px horizontal padding,
  14px medium text, 6px gap to a 16px icon.
- **Primary:** Graphite ground, Positive Ink text; hover drops to 80% opacity;
  focus draws a graphite border plus a 3px Rule ring at 30%.
- **Sizes:** `xs` 24px, `sm` 28px, default 32px, `lg` 36px, icon 32px square.
- **Secondary / Outline:** paper ground with a 1px Ash border; hover fills Mist.
  Used for "Reintentar", edit and cancel actions.
- **Destructive:** 10% Signal Red ground with full-strength red text (20% on
  hover) — a tinted caution, never a solid red block.
- **Ghost / Link:** no ground until hover; link adds an underline on hover only.
- **Press:** `active:translate-y-px`; disabled is 50% opacity and non-interactive.

### Chips / Badges
- **Style:** 20px tall, 18px radius, 8px horizontal padding, 12px medium text,
  optional 12px icon. `secondary` = Mist ground with graphite text (state like
  "Activa"); `outline` = Ash border with ink text (secondary state like
  "Inactiva"); `destructive` = tinted red.

### Cards / Containers
- **Corner Style:** 24px (from `rounded-4xl`, clamped).
- **Background:** Paper, with 20px internal padding and 24px between blocks.
- **Shadow Strategy:** one height — `shadow-sm` plus `ring-1 ring-foreground/5`.
- **Border:** none; the ring is the border.
- **Shared surface:** tables, permission lists and skeletons reuse the same
  `surfaceClass` string so every record sits in the identical panel.

### Inputs / Fields
- **Style:** 32px tall, 18px radius, transparent border, Ash at 50% as ground,
  10px horizontal padding; 16px text on small screens, 14px from `md`.
- **Focus:** border becomes Rule and a 3px ring at 30% appears; no glow, no
  colour shift.
- **Error / Disabled:** invalid inputs take a Signal Red border and ring at 20%;
  disabled is 50% opacity. Hints are 12px Slate; errors are 12px red with
  `role="alert"`.

### Navigation
- **Sidebar:** 16rem, Positive Ink ground, grouped under 12px uppercase-free
  Slate labels — "Espacio de trabajo", "Acceso", "Catálogo". Rows are 32px tall
  with a 14px radius, 12px padding, 16px Hugeicons and 14px text.
- **States:** hover and active both fill Mist (`--sidebar-accent`) with ink text;
  the active row also goes medium weight. The primary "Nuevo reglamento" action
  is an outline pill with a 1px ring, sitting directly under the wordmark.
- **Header:** sticky, 56px, page ground with a bottom border; trigger, vertical
  separator, then the `Sports / Section` breadcrumb. Mobile collapses the
  sidebar into a sheet at 18rem.

### Tables
- **Style:** inside the shared panel; 40px header rows, medium ink labels, 16px
  horizontal cell padding, 1px row dividers, Mist on hover.
- **Empty:** a dashed 22px panel with a title, one explanatory line and the
  create action — never a blank table with "No data".

### Dialogs
- **Style:** 24px radius, Paper ground, 24px padding, `sm:max-w-md`, `shadow-xl`
  plus ring, 100ms fade/zoom. Titles 16px medium; descriptions 14px Slate.
  Footer actions right-aligned, 8px apart.

### Page Header (signature)
The recurring composition that defines every screen: back link, `h1` with mono
identifier, a 65ch description, actions on the right. New pages start here; a
page without it reads as a different product.

### Permission Checklist (signature)
A panel of divided rows, each a checkbox with a name, description and mono code;
when the list exceeds six entries a search input filters it. Rows are 40–48px,
hovering fills Mist at 40%, and a checked row keeps that fill. This is the
product's most-used interaction and the model for future assignment lists.

## Do's and Don'ts

### Do:
- **Do** keep the chrome achromatic and reach for Signal Red or Green only for
  state.
- **Do** put every record in the shared panel: `shadow-sm` plus
  `ring-1 ring-foreground/5`.
- **Do** keep 18px radii on controls and 24px on panels.
- **Do** show the page header composition before the data: `h1`, mono meta,
  65ch description, actions.
- **Do** write Spanish copy for labels, actions and errors, and let the API's
  message through in `ErrorNotice` with its code.
- **Do** render `403` as "No tienes acceso" in place instead of hiding routes or
  nav items.
- **Do** set machine values — codes, IDs, counts — in 12px monospace.
- **Do** use 16px Hugeicons at `strokeWidth={2}` and 12px only inside badges.

### Don't:
- **Don't** introduce a hue accent, gradient, illustration or chart to make a
  page feel richer; no chart renders anywhere today.
- **Don't** stack shadows or lift panels on hover.
- **Don't** use a second radius family or fully round a panel.
- **Don't** switch to Lucide icons or a second font family.
- **Don't** dress a screen as a printed form — no boxed sections, stamps or
  letterhead borders.
- **Don't** ship a dark-mode toggle: `.dark` tokens exist in `styles.css` but
  nothing activates them, so they are unverified until audited.
- **Don't** fabricate catalog data, testimonials or metrics in mockups; the
  repository has none.
