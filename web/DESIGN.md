---
name: Sports
description: The federation's registry console.
colors:
  ground: "#f0efed"
  paper: "#ffffff"
  ink: "#17181a"
  muted-ink: "#5f5e5b"
  hairline: "#e6e5e2"
  fill: "#ecebe8"
  brand: "#f4551b"
  signal-red: "oklch(0.52 0.2 27.325)"
  signal-green: "oklch(0.508 0.118 165.612)"
  signal-amber: "oklch(0.66 0.17 80)"
typography:
  display:
    fontFamily: "Inter Variable, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.875rem"
    fontWeight: 600
    lineHeight: 1.17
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
  panel: "20px"
  frame: "28px"
  control: "999px"
  tile: "12px"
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
    backgroundColor: "{colors.ink}"
    textColor: "#fafafa"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 12px"
  button-primary-hover:
    backgroundColor: "oklch(0.19 0.004 260 / 0.8)"
  button-outline:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 12px"
  input:
    backgroundColor: "oklch(0.935 0.004 95 / 0.5)"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 10px"
  badge-secondary:
    backgroundColor: "{colors.fill}"
    textColor: "{colors.ink}"
    typography: "{typography.meta}"
    rounded: "{rounded.control}"
    height: "20px"
    padding: "0 8px"
  card:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.panel}"
    padding: "20px"
  nav-pill-active:
    backgroundColor: "{colors.ink}"
    textColor: "#fafafa"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    height: "32px"
    padding: "0 14px"
---

# Design System: Sports

## Overview

**Creative North Star: "The Federation Console"**

The registry is run from a console, not a document: one frosted frame floating on
a field of light, sections named in a row of pills, and every action a black
capsule the hand already knows. The product's job is unchanged — a canonical
catalog and a governed ruleset lifecycle — but the surface now behaves like
working software someone returns to all day, not an admin template with a
sidebar.

The orange mark and orange dots carry identity and live status; they never
carry prose. Depth comes from the field behind the frame and the frost of each
panel, not from stacked shadows. Density stays compact (32px controls, 40px table
headers) because catalogs are read in rows, and the page title — 24px on phones,
30px from `sm` up, tight — is the only element allowed to be loud.

**Key Characteristics:**

- Warm ground `#f0efed` under a colour field; from `md` up the app is a frosted
  28px frame inset 16–20px, and on phones it is edge to edge.
- Frosted panels: 55–60% white, a `white/55` border and an inset top highlight;
  the frame is the only layer that blurs.
- Black capsules for actions and the active nav pill.
- Orange only as the mark and status dots; the field's other hues are light,
  never UI colours.
- Three destinations: pills in the top bar from `md` up, a bottom tab bar on
  phones; no labelled sidebar and no second tier.
- Inter for everything; monospace for codes, IDs and counts.
- Spanish copy, explained errors, and `403` shown rather than hidden.
- Hugeicons at 16px with a 2px stroke, never Lucide.

## Colors

A warm neutral ground with a single saturated mark. The palette is restrained on
purpose: the catalog is the content, and the orange is the one thing that says
"the federation's system".

### Primary

- **Ink** (`#17181a`): primary buttons, the active nav pill, headings, table
  text, the focus outline. It is the action colour, not a background colour.

### Secondary

- **Brand Orange** (`#f4551b`): the 36px logo tile and small status dots. It
  reaches 3.41:1 against white — enough for a
  graphic or an icon, never for body text or a small label.

### Neutral

- **Ground** (`#f0efed`): the page behind the frame and the canvas behind
  dialogs. It is what separates the frame from the window.
- **Paper** (`#ffffff`): the frame, every card, every table panel, popovers.
- **Hairline** (`#e6e5e2`): the frame ring, card rings, table dividers, the
  header rule. Always 1px, never heavier.
- **Fill** (`#ecebe8`): input and textarea ground at 50%, inactive nav hover,
  secondary badges, row hover.
- **Muted Ink** (`#5f5e5b`): descriptions, hints, meta text, inactive pill
  labels — 6.48:1 on paper, so secondary copy is still readable at 12px.

### Signals

- **Signal Red** (`oklch(0.52 0.2 27.325)`): errors, destructive actions,
  invalid fields. A 10% tint with full-strength text, never a solid red block.
- **Signal Green** (`oklch(0.508 0.118 165.612)`): one job — a healthy service.
- **Signal Amber** (`oklch(0.66 0.17 80)`): a degraded state, where the service
  answered but is not healthy. A dot only: 3.16:1 on paper is enough for a mark,
  never for text.

### Named Rules

**The Orange-Is-A-Mark Rule.** Orange fills, dots and icons, never small text on
white. At 3.41:1 it fails body contrast, and its rarity is what makes it read as
identity rather than decoration.

**The Frosted Rule.** A surface is glass: translucent white, 20–28px of blur, a
`white/55` border and one inset highlight. It never becomes an opaque card and
never stacks blur inside another frosted surface.

**The Three-Signal Rule.** Red failed, amber degraded, green reachable. Each
signal carries exactly one meaning across the product; none of them decorates.

### Theme

- **Dark tokens:** `.dark` in `styles.css` re-maps ground, paper, hairlines, ink
  and signals for the same components; no component carries a light-only colour.
- **Storage:** the choice persists in `localStorage` under `sports.theme`;
  without a value the system preference decides.
- **No flash:** an inline script in `__root.tsx` sets the `dark` class before the
  body paints; the toggle in the top bar only rewrites the stored choice.
- **Control:** icon-only ghost button (`ThemeToggle`), sun in dark mode and moon
  in light, with the shadcn tooltip and `color-scheme` kept in sync.

## Typography

**Display Font:** Inter Variable (with ui-sans-serif, system-ui)
**Body Font:** Inter Variable (same stack)
**Label/Mono Font:** the platform monospace stack for machine values.

**Character:** One neutral grotesque, tightly tracked at display size and plain
at reading size. Hierarchy is size and weight; monospace marks data.

### Hierarchy

- **Display** (600, 1.875rem/30px, line-height 1.17, tracking -0.025em): the page
  `h1` only.
- **Title** (500, 1rem/16px): card titles, dialog titles, the wordmark.
- **Body** (400, 0.875rem/14px, line-height 1.43): table cells, descriptions,
  form values, nav pills. Descriptions cap at 65ch with `text-pretty`.
- **Label** (500, 0.875rem/14px): form labels, table headers, buttons; badges at
  12px.
- **Meta** (400, 0.75rem/12px, monospace): codes, IDs, counts, the mono line next
  to an `h1`.

### Named Rules

**The Inter-Only Rule.** One family carries the product. A second display face
is a redesign.

**The Mono-Is-Data Rule.** Monospace only for values a machine owns.

## Layout

From `md` up the window holds a frame: `16px` of ground at the edges, `20px`
from `lg`. The frame is frosted, 28px radius, a 1px light hairline, and clips its
own header. Inside, a 64px top bar runs edge to edge: the orange mark and "Sports"
on the left, four section pills (Resumen, Instituciones, Deportistas,
Configuración) centred, and the theme toggle plus the account menu on the right.

There is no second navigation tier. Resumen, Instituciones and Deportistas are
the workspace: Resumen is the working overview — the most recent rulesets with
the state of their latest revision, the size of the catalog and organization, and
live API status — while Instituciones lists the clubs and their teams and
Deportistas lists the athlete identities and their affiliation history.
Configuración is the hub for the rest — Gestión de usuarios (Cuentas, Roles and
Permisos as tabs of one screen), Organización (Barrios), Catálogo (Disciplinas,
Capacidades, Reglamentos) and Sistema (API status) — and every page of the hub
keeps the Configuración pill active.

The content column takes the rest: `max-w-7xl` (1280px), 16px gutters growing to
32px from `lg`, 24px vertical padding growing to 32px. Pages are vertical stacks
of 24px (32px on the overview).

The page header is fixed in shape: optional back link, `h1` at 30px with its mono
meta on the baseline, a 65ch description, actions right-aligned. Below `sm` the
title and description take the full width and the actions wrap to their own
right-aligned row. Forms stack fields 16px apart with 6px between label, control
and hint; panels pad 20px.

Below `md` (768px) the shell is a phone app, not a narrowed window. The frame
is the window: edge to edge, a lighter frost at 58% so type keeps its contrast
over a full screen of colour, no radius and no border because there is no edge
left to catch the light. The top bar is one
56px row — mark, wordmark, theme toggle and account — that grows by
`env(safe-area-inset-top)`. The section pills leave the bar and become a bottom
tab bar (see Nav Pills), so no destination hides behind a scroll and both sit
under the thumb. The bar, the scroll area and the tabs are the three rows of the
frame: the tabs are a row, never an overlay, so the content's scroll ends at
their hairline and no scrollbar runs behind them. The document never scrolls
either — `main` is the scroll container, so a long page cannot push the bar or
the tabs or grow a window scrollbar.

Tables scroll inside their panel rather than compressing columns. Touch targets
grow to 44px in the bar and 48px in the tabs; a 32px control that is not in the
chrome keeps its density inside the page.

**The One Frame Rule.** From `md` up, content never touches the window edge; the
ground always shows around the frame. On phones the frame is the window.

**The 65ch Rule.** Explanatory copy stays under 65 characters per line.

## Elevation & Depth

The field carries the depth. Four soft colour fields — orange, blue, amber and
violet — sit on the ground under a light veil; the frame frosts them, so that
colour reads as light behind the glass instead of paint on it. Panels do not
blur: they sit on the already-frosted frame and only add tint, a 1px border and
an inset highlight along the top edge, because a blur inside a frosted surface
can only sample that surface. Overlays (dialogs, menus, popovers) are portalled
over the page itself, so they frost for real and float higher, with a 100ms
fade-and-zoom from 95%.

### Shadow Vocabulary

- **Frost** (`inset 0 1px 0 rgb(255 255 255 / 0.6)`): every panel, the top edge
  catching the light. Panels carry no drop shadow — it would show through their
  own translucent fill.
- **Frame** (`0 40px 80px -48px rgb(23 24 26 / 0.45)`): the window floating on the
  field, ambient, never directional; it returns at `md`, the phone frame has no
  edge to lift.
- **Overlay** (`0 20px 25px -5px rgb(0 0 0 / 0.1), 0 8px 10px -6px rgb(0 0 0 / 0.1)`):
  dialogs, dropdowns and popovers, always with the glass border.

### Named Rules

**The One Blur Rule.** One frosted layer per stack. The frame frosts the field;
panels sit on that frost and never blur again, because a blur inside a frosted
surface can only sample the surface, not the field. Overlays are portalled, so
their blur is real.

## Shapes

Three shapes, each with one job. The frame is 28px; panels, cards and dialogs are
20px; every control — button, input, textarea, select, badge, nav pill — is a
full capsule. The logo tile is the one 12px square, and avatars are circles.
Borders are always 1px. Pressing a button moves it down 1px.

**The Capsule Rule.** If you press it or type into it, it is a capsule. If it
holds a record, it is a 20px panel.

## Components

### Buttons

- **Shape:** full capsule, 32px tall, 12px horizontal padding, 14px medium text,
  6px gap to a 16px icon.
- **Primary:** Ink ground, near-white text; hover drops to 80%; focus adds a 2px
  Ink outline at 2px offset.
- **Sizes:** `xs` 24px, `sm` 28px, default 32px, `lg` 36px, icon 32px circle.
- **Secondary / Outline:** paper ground with a 1px hairline; hover fills with the
  fill token. Used for "Reintentar", edit and cancel.
- **Destructive:** 10% Signal Red ground with full-strength red text, 20% on
  hover.
- **Ghost / Link:** no ground until hover; link underlines on hover only.

### Nav Pills

- **Style:** capsule, 32px tall, 14px text, 14px horizontal padding. Active is
  Ink with near-white text and `aria-current="page"`; inactive is Muted Ink,
  filling with the fill token on hover.
- **Tabs:** Resumen, Instituciones, Deportistas and Configuración. Instituciones
  stays active on its detail pages and on team pages; Deportistas stays active
  on athlete pages. Configuración opens the hub; the pill stays active on every
  hub page (Cuentas, Roles, Permisos, Barrios, Disciplinas, Capacidades,
  Reglamentos, API).
- **Placement:** centred in the top bar on `md` and up, so the logo and the
  account actions balance around the middle.
- **Mobile:** the pills are not rendered; the same four destinations become
  **bottom tabs**: the last row of the shell, above the safe area, on the card
  ground with a 1px top hairline. Each tab is a 48px target; on phones
  Instituciones, Deportistas and Configuración shorten to Clubes, Atletas and
  Ajustes so the four tabs fit, and the 20px icons are hidden below `sm` where
  the labels alone carry the tab. The active one is an Ink capsule, the inactive
  one Muted Ink.
  `aria-current="page"` marks the active tab exactly as in the top bar.

### Chips / Badges

- **Style:** capsule, 20px tall, 8px horizontal padding, 12px medium text.
  `secondary` = fill ground with ink text; `outline` = hairline with ink text.

### Cards / Containers

- **Corner Style:** 20px.
- **Background:** frosted paper (55–58% white) over the frame's frost, a
  `white/55` border and 20px padding.
- **Shadow Strategy:** the inset top highlight only; no drop shadow at rest,
  because it would show through the translucent fill.
- **Shared surface:** tables, permission lists and skeletons reuse the same
  `surfaceClass` string.

### Inputs / Fields

- **Style:** capsule, 32px tall, transparent border, fill at 50% as ground, 10px
  padding; 16px text on small screens, 14px from `md`.
- **Focus:** the capsule keeps its fill, gains the Rule border and a 2px Ink
  outline at 2px offset. The outline is what clears 3:1; the ring alone never
  did.
- **Error / Disabled:** invalid fields take a Signal Red border and ring at 20%;
  disabled is 50% opacity. Hints are 12px Muted Ink; errors are 12px red with
  `role="alert"`.

### Tables

- **Style:** inside the shared panel; 40px header rows, medium ink labels, 16px
  horizontal cell padding, 1px dividers, fill on hover.
- **Scroll:** the table scrolls inside shadcn's `ScrollArea` with the horizontal
  bar only; the panel keeps its radius and hairline.
- **Mobile:** secondary columns collapse below `sm`/`md` so a phone shows the
  primary column, the status and the actions without a sideways scroll; the
  scrollable panel stays as the fallback for anything that still does not fit.
- **Empty:** a dashed 20px panel with a title and one explanatory line. Without
  filters it offers the create action; with filters it says "Sin resultados" and
  offers "Limpiar filtros" instead.
- **Truncation:** clipped cells use `Hint`, which opens the shadcn tooltip only
  while the text is actually cut off. Never use the native `title` attribute.

### Tooltips

- **Style:** shadcn `Tooltip` (Paper on Ink, 12px text, 20px radius, 4px
  offset).
- **When:** icon-only controls always get one; text gets one only when it is
  truncated, never to repeat a value that is already visible.

### Dialogs

- **Style:** 20px radius, Paper, 24px padding, `sm:max-w-md`, `shadow-xl` plus a
  hairline ring, 100ms fade/zoom.

### Page Header (signature)

Back link, 24px `h1` on phones and 30px from `sm` up, with mono identifier, 65ch
description and actions on the right. On a phone the title wraps instead of
truncating and the actions drop below it, aligned to the end. Every screen
starts here.

### System States

- **Loading:** the page skeleton for a detail route, table rows for a list, and
  divided rows for a checklist or catalog. Skeletons reuse `surfaceClass` and
  keep the rhythm of the content they replace. A partial refetch keeps the
  previous rows and shows the toolbar spinner instead of the skeleton.
- **404 and route errors:** full-screen on the ground: the wordmark above a
  `max-w-sm` paper panel (20px radius, 24px padding), heading, one line of
  Spanish explanation, and the actions.

### Permission Checklist (signature)

Divided rows in a panel, each a checkbox with name, description and mono code; a
search input filters past six entries. Rows fill on hover; a checked row keeps
the fill. The model for future assignment lists.

## Do's and Don'ts

### Do:

- **Do** keep the frame inset and let the field show through every frosted
  surface; keep panels at 50% white or more so text stays legible.
- **Do** use Ink capsules for actions and the active pill; orange never carries
  small text.
- **Do** keep 20px panels and capsules for controls.
- **Do** start every screen with the page header composition.
- **Do** write Spanish copy for labels, actions and errors, letting the API's
  message through with its code.
- **Do** render `403` as "No tienes acceso" in place.
- **Do** keep the 2px Ink focus outline on every focusable control.
- **Do** honour `prefers-reduced-motion` by dropping movement, keeping colour.

### Don't:

- **Don't** add a second accent hue; orange is the only chromatic mark.
- **Don't** put orange text on white, or white text inside a small orange label.
- **Don't** reintroduce a labelled sidebar, a breadcrumb bar, a rail or any
  second navigation tier; the hub is the directory.
- **Don't** put accounts, roles, permissions, disciplines, capabilities or
  rulesets in the section pills; they are configuration, not the workspace.
- **Don't** make a panel opaque or stack one frosted surface inside another; the
  blur must always be frosting the field.
- **Don't** switch to Lucide icons or a second font family.
- **Don't** add a colour without defining it in both themes; the top-bar toggle
  switches `.dark`, and both have to hold.
- **Don't** fabricate catalog data, metrics, charts or testimonials; the
  repository has none.
