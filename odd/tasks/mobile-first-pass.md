# Mobile-first pass

## Specs

- **S1** — From the request, verbatim: "revisa todas las paginas, deben ser
  mobile first".
- **S2** — Scope: layout and responsive behaviour of every page and shared
  component. No change to routes, copy, data, permissions or the API.
- **S3** — Constraints: base styles target a 320px phone; `sm`/`md` only add
  what a wider screen can use; `web/DESIGN.md` stays the visual source of truth
  and is updated where the phone behaviour is new.

## Decisions

- The page title is 24px and wraps on phones; from `sm` it is the 30px signature
  title and may truncate. The actions line drops below the title and wraps at
  the end.
- List tables keep the primary value, status and actions on a phone. Dates,
  descriptions, origin, parameters and the transition actor collapse below
  `sm`/`md`; the panel's horizontal `ScrollArea` remains the fallback.
- The list toolbar is a two-column grid on phones (from the earlier review) and
  the sort control no longer forces a 160px minimum below `sm`.
- Standalone screens (auth, 404, route error, session spinner) use `min-h-svh`,
  and the auth shell reserves the top and bottom safe areas.
- Unbreakable strings — emails and the API base URL — break instead of
  overflowing; the page header description breaks long words.
- The account tabs scroll horizontally instead of clipping.
- Skeleton rows and the page skeleton use fluid widths, so a 320px phone does
  not clip them.
- Touch targets and 32px control density stay as DESIGN.md defines them: the
  design system already documents 16px inputs on phones and 48px bottom tabs.

## Tasks

- **T1** — Page header, auth shell, session spinner, system screens.
- **T2** — Column priority in the users, roles, permissions, disciplines,
  capabilities, rulesets, versions and transitions tables.
- **T3** — Toolbar sort width, skeleton widths, long strings, tabs overflow.
- **T4** — `DESIGN.md` and `README.md` describe the phone behaviour.

## Log

- **L1** — Audited every route: overview, account, users, user detail, roles,
  role detail, permissions, capabilities, disciplines, discipline detail,
  modality detail, rulesets, new ruleset, ruleset detail, revision detail,
  settings hub, API status, the four auth pages and the 404/error screens.
- **L2** — What was already mobile-first stayed: the shell frame and bottom
  tabs, the toolbar grid, stacked forms, `sm:` form grids and the 16px mobile
  input from DESIGN.md.
- **L3** — Verification: `vp fmt`, `vp check`, `vp test`, `vp build`,
  `make format`, `make lint`, `make test`. The design detector reports only
  advisory font sizes inside vendored `components/shadcn/` files, which are not
  edited by hand. The rendered check at 320/390/768 could not run: the only
  Chromium available lacks system libraries (`libglib-2.0.so.0`), so there are
  no screenshots; the changes were verified by reading the computed classes and
  the built output, not visually.
