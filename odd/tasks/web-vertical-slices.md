# Web vertical slices

## Specs

- **S1** — From the request, verbatim: "el proyecto web no tiene una arquitectura
  vertical + clean como en api". After the mapping and cost were presented, the
  user chose the full refactor now.
- **S2** — Scope: every page leaves `src/routes/` for
  `src/features/<domain>/pages/`; each feature owns its endpoint calls
  (`api.ts`) and its TanStack Query keys and shared hooks (`queries.ts`);
  `src/lib/api/{client,session,jsonapi}.ts` stays the shared platform. A route
  file keeps only `createFileRoute`, `head`, `validateSearch` and `component`.
- **S3** — Non-goals: no new dependency, no behaviour change, no copy change, no
  new endpoint, no server-side proxy (tokens stay in `localStorage`), and no
  hand edit of `components/shadcn/` or `routeTree.gen.ts`.
- **S4** — Constraints: the `web/AGENTS.md` rules; `vp check`, `vp test` and
  `vp build` must pass; UI copy stays Spanish and everything else English.

## Decisions

- Clean Architecture maps to the web as: `api.ts` is the adapter, `queries.ts`
  is the cache contract shared by pages, `pages/` is the view, `routes/` is the
  URL adapter and `lib/api` is the platform. No `domain/` folder: for CRUD whose
  only dependency is JSON:API over HTTP, an entity layer with no rules would be
  ceremony.
- Boundaries follow the API slices: `auth`, `access` (users, roles,
  permissions), `disciplines` (with modalities), `capabilities`, `rulesets`,
  `settings` (hub plus API status/health) and `overview`.
- A feature imports another feature's `api.ts` or `queries.ts` and never its
  `pages/` or `components/`, which keeps the slices acyclic like
  `internal/<domain>/` in the API.
- Page components read the URL through `useParams({ from })` and
  `useSearch({ from })` instead of `Route.useParams()`, so a page does not import
  its route file back.
- Query keys keep their exact cache arrays (`["users", id]`,
  `["ruleset-versions", id]`…), so cache semantics do not change.
- `useSession` moved to `lib/api/session.ts`, next to the store it reads;
  `useHealth` belongs to `settings` because the API status page is its only
  caller.

## Tasks

- **T1** — Platform: `writeDocument`/`toMany` moved into `jsonapi.ts`;
  `useSession` moved into `session.ts`.
- **T2** — `api.ts` and `queries.ts` for the seven slices; `lib/api/resources.ts`
  and `lib/api/queries.ts` deleted.
- **T3** — Pages moved with markup and behaviour untouched; feature-only
  components (`access-tabs`, `permission-checklist`, `capability-editor`) moved
  inside their slice.
- **T4** — Routes reduced to `createFileRoute` + `head` + `component`
  (`validateSearch` kept for the reset-password token).
- **T5** — `web/AGENTS.md`, `web/README.md` and the root `AGENTS.md` describe
  the new cut.

## Log

- **L1** — The request started from the observation that the web app had no
  vertical + Clean cut like `api/`. The mapping and its cost were presented
  first; the user chose the full refactor over one slice or documentation only.
- **L2** — Mechanics: `git mv` for the moved components to keep their history;
  pages recreated with the same markup and updated imports; `Route.useParams`
  replaced by `useParams({ from })` in the four parameterised pages.
- **L3** — Verification: `vp fmt` formatted 103 files, `vp check` reported no
  lint or type errors, `vp test` passed 10 tests in 4 files and `vp build`
  completed. No behaviour or copy changed; `routeTree.gen.ts` was not edited.
- **L4** — `make test` exposed a pre-existing failure unrelated to this change:
  `TestHealth` in `api/function_test.go` still decoded `attributes` as
  `map[string]string`, but the health resource has carried a `services` array
  since it was added. The test now decodes `status` and `services` explicitly,
  so the repository gate is green again.
