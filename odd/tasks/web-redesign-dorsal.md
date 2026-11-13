# Web redesign — Dorsal

## Specs

- **S1** — From the request: a complete redesign focused on the user
  experience, with forms that are not bland, shadcn as the base of every new
  component, zod validation and feedback, URL-friendly state, and an
  administrative dashboard. Championships, teams and players are the core; the
  rest supports them.
- **S2** — The user chose a new visual world, then accepted the Dorsal hand
  after two earlier hands were rejected. The world is a start list: chalk paper,
  ink bar, track-red mark, lane-yellow focus, square tags and a field-green
  pizarra. The user asked for "más calma y precisión" as the refinement.
- **S3** — Constraints: keep shadcn components, do not invent components or
  data, forms open in right-side sheets, collection state lives in query
  parameters, and API changes need confirmation.
- **S4** — Confirmed API scope: global read of teams (institution name and
  roster size) and enriched global read of athletes (current institution and
  team, filters by institution, team and open affiliation). No results,
  fixtures, standings or championship team registration.

## Decisions

- The shell has five destinations: Resumen, Campeonatos, Equipos, Jugadores and
  Registro. There is no sidebar or second navigation tier.
- Championships, teams and players own the daily routes; seasons, institutions,
  neighborhoods, catalogs, access and API status live under Registro.
- The dashboard reads the real API: counts, championships with
  `competitions_count`, recent registrations, roster size by institution and the
  three attention groups. Nothing is fabricated.
- Dorsal does not invent jersey numbers. Players show initials tags; machine
  values use mono; championships and teams use square icon tags.
- Filters, page, size and sort live in the URL through `useListSearch`; search
  input is debounced before it writes the URL.
- Forms use `FormSheet`, react-hook-form and zod. The first invalid field gets
  focus; the API error stays in the sheet; success closes it and raises a toast.
- The competition form is a cascade: discipline → modality → ruleset →
  published revision. It prevents a competition from pinning an unpublished or
  mismatched revision.
- The API adds `GET /api/admin/teams`, `GET /api/admin/championships`,
  `competitions_count` on championships, and current institution/team labels
  plus filters on the athlete list. The OpenAPI document and README change with
  them.

## Tasks

- **T1** — API read models: global teams, global championships with competition
  count, enriched athletes, OpenAPI and repositories.
- **T2** — Dorsal tokens and shell: Barlow, chalk/ink/track/lane/field palette,
  top bar, mobile tabs, page header, tables, tags and the pizarra.
- **T3** — Dashboard with real data and attention items.
- **T4** — Championships list, detail and competition sheet.
- **T5** — Teams list, team sheet and team detail back link.
- **T6** — Players list, athlete sheet and filters.
- **T7** — Registro hub, auth shell and copy alignment; README, AGENTS and
  DESIGN.md.
- **T8** — URL search state for the core lists and detail rosters; toasts and
  shared forms.
- **T9** — Player names/photo, computed juvenile category and team crest with a
  private bucket and signed direct uploads.

## Log

- **L1** — Read the existing Finexy design system, the shell, list controls,
  tables, forms and the Go athlete/organization/competition slices before
  editing. The API already modelled seasons, championships and competitions but
  had no global championship route and a bug where a nested championship list
  ignored the season path id; both were fixed.
- **L2** — Added the global team and athlete read models with repository tests.
  The team summary joins the institution and counts the current roster; the
  athlete summary resolves the open affiliation and most recent roster entry,
  and supports `search`, `institution_id`, `team_id` and `affiliation`.
- **L3** — Replaced the visual layer with Dorsal: Barlow Condensed/Barlow,
  square surfaces, ink bar, track-red rule, lane focus, field pizarra, status
  stamps and sheets. Removed the glass and capsule overrides from
  `styles.css`; kept the vendored shadcn files untouched.
- **L4** — Added URL-backed list state for every collection page (championships,
  teams, players, institutions, seasons, catalogs, access and detail rosters);
  added the Registro hub, auth shell and the new navigation. The shared
  name/description and batch forms now open in sheets too.
- **L5** — Verification: `vp check`, `vp build`, `vp test` (24 tests), `go test
  ./...`, `go build ./...`, `make format`, `make lint` and the API route coverage
  test. The design detector reports zero findings on the changed UI targets.
  Visual capture is not possible on this host: Chromium lacks
  `libglib-2.0.so.0` and the other browser libraries, so the rendered result was
  reviewed from code and the built output, not from screenshots. The mock files
  under `web/.impeccable/mocks/` are the approved design reference; they are not
  shipped.
- **L6** — Player profile: first/last name replacement, optional photo, and a
  juvenile tag computed from the active season's reference date and configurable
  `juvenile_max_age`. Team detail and list show the crest. Files live in a
  private GCS bucket and a generic `media` table (owner, collection, disk, path,
  MIME, size, dimensions, version); every resource exposes a `media` array
  instead of photo/crest columns. Uploads use signed PUT URLs, a browser-side
  512×512 WebP normalization (center crop for photos, transparent fit for
  crests) and a confirm step that reads the object header and validates type,
  square shape and 128–2048 px.
- **L7** — The existing local athletes lost their single `name` value by
  decision; the profile shows "Sin nombre" until staff re-enter names. The API
  media feature is disabled until `MEDIA_BUCKET` and its credentials are set.
- **L8** — Verified the signed-media path end to end against local floci-gcp:
  signed PUT, direct upload, metadata confirm, signed GET and image download.
  The browser-side upload was not clicked because the host has no browser
  libraries.
- **L9** — Known limits: the supporting pages (institutions, neighborhoods,
  catalogs, access, rulesets) inherit Dorsal tokens and shared components but
  have not received a page-by-page redesign; some still use the in-memory
  `useListState`. The dashboard’s "active season" is inferred from the season
  dates because the API has no active flag. Championship team registration and
  results remain out of scope.
