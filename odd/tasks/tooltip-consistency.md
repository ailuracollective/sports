# Tooltip consistency

## Specs

- **S1** — From the review of the ruleset listing: "estas usando el tooltip
  nativo, usa el de shadcn en toda la app", and then "evalúa bien dónde colocas
  el tooltip: en algunas partes no es necesario o es redundante, por ejemplo en
  cuentas colocas tooltip sobre el nombre mostrando el mismo nombre, y en la
  shell donde sería útil no lo colocas".
- **S2** — Acceptance: no native `title` attribute left outside the vendored
  shadcn components; a tooltip never repeats a fully visible value; icon-only
  shell controls get one.
- **S3** — Constraints: `src/components/shadcn/` is vendored and excluded from
  formatting and linting (`web/AGENTS.md`); do not edit it by hand. Follow
  `DESIGN.md`.

## Tasks

- **T1** — `Hint` (`src/components/app/hint.tsx`) wraps a truncated text in the
  shadcn tooltip and measures overflow with a `ResizeObserver`, so the tooltip
  opens only while the text is cut off. Without a label it renders a plain span.
- **T2** — Replace every native `title` on app components and routes with
  `Hint`: accounts, roles, permissions, disciplines, modalities, capabilities,
  the permission checklist, ruleset versions and the ruleset list.
- **T3** — Move the truncation classes onto the `Hint` span inside the row
  links, so the measurement matches what is clipped.
- **T4** — Shell: the three icon-only rail buttons (`app-shell.tsx`) now use the
  shadcn tooltip with `side="right"` instead of native `title`.
- **T5** — Document the rule in `web/DESIGN.md` (Tables → Truncation, Tooltips).

## Log

- **L1** — The first pass converted the native `title` attributes one to one,
  including names that fit their column, so hovering showed a tooltip with the
  same text already visible. Overflow detection fixes the cause: long values
  keep the hint, short ones do not.
- **L2** — Names are row links. `truncate` was on the `Link`, so measuring the
  inner span could never detect the clip; the class moved to the `Hint` span
  and the `Link` keeps the typography.
- **L3** — The shell no longer uses the `dashboard-01` sidebar, so its
  `SidebarRail` native `title` is dead vendored code and stays untouched. The
  live shell is the icon rail in `app-shell.tsx`, which now has the tooltips.
- **L4** — Verification: `vp fmt`, `vp lint`, `vp test` (5 tests, including
  `hint.test.tsx`) and `vp build` passed.
