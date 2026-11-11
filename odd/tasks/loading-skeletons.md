# Loading skeletons

## Specs

- **S1** — From the request, verbatim: "añade skeletons durante la carga de
  datos".
- **S2** — Scope: every surface that loads data and currently shows a misleading
  empty state, an ellipsis or nothing at all. No data, copy, route or API
  changes.
- **S3** — Constraints: skeletons reuse the committed surface (`surfaceClass`),
  announce `aria-busy` plus an `sr-only` "Cargando", and disappear as soon as the
  data arrives.

## Decisions

- A list keeps `TableSkeleton` for its first load; a re-fetch keeps the rows and
  shows the toolbar spinner (from the earlier review).
- `ListSkeleton` is the divided variant for the assignment checklists and the
  capability catalog, matching the rows they replace. Before, both showed
  "nothing to assign" while loading.
- The session email (overview and account) and the catalog counts are small
  inline skeletons, so a pending request never reads as missing data.
- The API status page skeletons the overall state and two service rows instead
  of painting "Comprobando" with a green dot.

## Tasks

- **T1** — `ListSkeleton` in `components/app/page.tsx`.
- **T2** — `loading` prop on `PermissionChecklist` and `CapabilityEditor`, wired
  from the user, role, ruleset and revision pages.
- **T3** — Inline skeletons in the overview, account profile, effective
  permissions and API status.
- **T4** — `DESIGN.md` documents the loading states.

## Log

- **L1** — The largest gap was the assignment checklist: while its catalogs
  loaded it rendered the "Todavía no hay nada que asignar" empty state, inviting
  the user to act on data that had not arrived.
- **L2** — Verification: `vp fmt`, `vp check`, `vp test` (16) and `vp build`.
