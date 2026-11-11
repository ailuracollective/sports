# HTTP list pagination, sorting and filtering

## Specs

- **S1** — From the request, verbatim: "creo que no se esta usando las
  capacidades de paginacion, filtrado y demas de los endpoints, revisa el
  backend". The review found pagination and sorting served but unused by the
  web, no filters at all and no row total; the user chose the full scope,
  including server-side filtering.
- **S2** — Scope: `filter[<field>]` on the text lists, `meta.total` on every
  collection, the OpenAPI contract, and a web that uses pagination, sorting and
  filters everywhere while reading whole collections where a `PUT` replaces the
  set.
- **S3** — Non-goals: no OR search across several fields, no `include` or
  `fields[...]` exposure, no new routes, no permission changes, no media-type
  change.
- **S4** — Constraints: `api/AGENTS.md` and `web/AGENTS.md`; contract, tests and
  documentation in the same change.

## Decisions

- `query.Filter{Field, Value}` mirrors `query.Sort`: the public field travels
  through the use case and the repository maps it to a column, so HTTP parameter
  names never reach SQL and no second hierarchy appears.
- Only text attributes are filterable, and only where the page has a search
  box: users `name`/`email`; permissions, roles and their assignment lists
  `name`; disciplines and modalities `code`/`name`; capabilities and rulesets
  `code`/`name`. Versions and transitions have no text attribute and keep
  page/sort only.
- The match is a case-insensitive contains, reusing `database.LikeContains` and
  `database.LikeEscape`. Values are trimmed, capped at 200 characters, and an
  empty value means no filter.
- `meta.total` is the count `PageLinks` already uses to compute the last page,
  so both describe the same request. No counting endpoint is added.
- The capability catalog lives in code, so its filter is an in-memory equivalent
  of the SQL one (`filterDefinitions`), not a second query path.
- Transition sorting was declared in `Params` but every value was rejected
  because the field map was empty; it now accepts `created_at`, which the
  repository already mapped.
- Web: one shared `useListState`/`ListToolbar`/`Pagination` with a 300 ms
  debounce, instead of per-page state. Query keys embed the query and
  invalidation keeps using the feature prefix (`["roles"]`), because list keys
  live under it.
- Assignment screens (user roles, direct permissions, role permissions, the
  capability editor and the discipline/modality selectors) read the whole
  collection with `allPages`: a `PUT` replaces the set, and the previous
  first-page read silently deleted everything beyond it.

## Tasks

- **T1** — `query.Filter`, `ListConfig.Filters`, parsing and `web.PageMeta`.
- **T2** — Filters in the auth, discipline and ruleset repositories (users,
  permissions, roles and their assignment lists, disciplines, modalities,
  rulesets) plus the in-memory capability catalog.
- **T3** — Handlers pass filters and write `meta.total` on all 12 list
  operations; transitions accepts its documented sort.
- **T4** — OpenAPI: reusable page/size/sort/filter parameters, per-operation
  sort fields and the collection conventions.
- **T5** — Web: `lib/api/list.ts`, list APIs and keys, `list-controls`, the list
  pages, overview counts through `meta.total` and `allPages` for assignments.
- **T6** — Tests: query parsing, HTTP filter plus total, repository filters per
  slice, the in-memory catalog filter and the web pagination helpers.

## Log

- **L1** — The review found the API paginated and sorted while the web ignored
  both, and that the assignment screens could delete rows beyond page one.
- **L2** — Filtering was added at the same seam as sorting, so a new field is
  one entry in `ListConfig` and one entry in the repository column map.
- **L3** — Verification: `gofmt`, `go vet ./...`, `go test ./...`; `vp fmt`,
  `vp check`, `vp test`, `vp build`; `make format`, `make lint`, `make test`.
- **L4** — The Resumen counted the catalog with `page[size]=1`, which the API
  rejects (only 10, 25, 50 and 100), so its five lists showed the `invalid_query`
  error. Fixed it to `10` and typed `ListQuery.size` as `10 | 25 | 50 | 100` in
  `lib/api/list.ts`, with the toolbar reading the same `PAGE_SIZES` constant, so
  an unsupported size is now a type error instead of a runtime 400.
- **L5** — Sorting by any `LOWER(...)` field returned 500 (`no such column:
  LOWER(role.name)`). Root cause: `database.OrderBy` fed bun's `Order`, which
  splits at the first space and quotes the first token, so the expression became
  a quoted identifier. Sorting had never been exercised by the web until this
  change. `OrderBy` now returns one raw expression for `OrderExpr`, the 11 list
  queries use it, and the repository tests sort by `name` (an expression) in
  auth, discipline and ruleset, plus an HTTP test for `/api/admin/roles?sort=name`.
  Verified against a real server: every list endpoint with the web's exact
  query string returns 200, `meta.total` matches, and modalities/rulesets sort.
- **L6** — Design critique of `list-controls` (18/40, report in
  `.impeccable/critique/`) drove the toolbar polish: visible labels for every
  field and a note that filters combine, a filtered empty state with "Limpiar
  filtros" instead of the create CTA, `keepPreviousData` plus a busy spinner so
  filtering no longer replaces the table with a skeleton, `autoComplete="off"`,
  a two-column mobile grid with no fixed 240px inputs, and the same clear
  action in the toolbar. Deferred: search params in the URL, Enter/Escape
  shortcuts and a single OR search across name and code.
