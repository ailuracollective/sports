# Organization identities

## Specs

- **S1** — Issue #126, "feat: manage neighborhoods, institutions and teams":
  > The MVP needs stable identities for neighborhoods, institutions and their
  > teams before competitions can register entrants.
- **S2** — Goal, verbatim:
  > Authorized staff can manage neighborhoods, institutions and teams while
  > preserving their distinct identities.
- **S3** — Scope, corrected by review:
  > Create, list, read and update neighborhood and institution records.
  > Associate each institution with a neighborhood; associate teams with an
  > institution and allow multiple teams per institution.
  > Prevent invalid or ambiguous identity relationships and retain referenced
  > records.
- **S4** — Acceptance criteria, corrected by review:
  > An institution can own multiple teams without duplication.
  > An institution may reference one neighborhood; a team has one identifiable
  > owning institution and no direct neighborhood link.
  > Neighborhood and institution are not conflated.
  > Permission-protected JSON:API operations, persistence migrations, tests and
  > API documentation are available.
- **S5** — Decisions:
  - One slice, `internal/organization`, owns `neighborhoods`, `institutions` and
    `teams`, mirroring how `internal/discipline` owns the catalog and its
    modalities.
  - The id is the stable identity. Neighborhoods and institutions may share a
    display name; a team name is unique per institution, case-insensitively.
  - An institution requires one neighborhood. A team has a required, immutable
    owning institution and no direct neighborhood: its location comes from the
    institution.
  - Neighborhoods always exist and have no active or retired state. They can
    be created, read, listed and edited, never deactivated.
  - Institutions can be deactivated even while they own active teams, and
    reactivated afterwards. Teams can be deactivated but not reactivated.
  - Migration `20260114000000` creates the final schema and quarantines a
    pre-existing incompatible `teams` table as `teams_legacy` instead of
    dropping it. Migration `20260116000000` repairs databases where the earlier
    shape put the neighborhood on teams, and `20260117000000` makes the
    institution neighborhood required on databases where it was added nullable.
  - Permission catalog and admin grants are extended by auth migrations
    `20260115000000` and `20260118000000`; `20260119000000` and
    `20260120000000` remove the unused neighborhood/team reactivation and
    neighborhood deactivation permissions, and `20260120000000` also drops the
    neighborhood active column.

## Tasks

- **T1** — Domain entities and shared name/description validation.
- **T2** — Migrations `20260114000000_create_organizations`,
  `20260116000000_repair_organization_neighborhood` and
  `20260117000000_require_institution_neighborhood` with the unique team name
  index, the required institution neighborhood link and the legacy-table
  quarantine.
- **T3** — Bun repositories for the three identities, including institution
  deactivation/reactivation and team deactivation.
- **T4** — Use cases for create, list, get, update, deactivate and reactivate,
  with required-neighborhood validation for institutions and active institution
  validation for teams.
- **T5** — JSON:API handlers, routes and request schemas behind named
  permissions.
- **T6** — Auth permissions catalog, migration and admin grants.
- **T7** — Composition root wiring, OpenAPI contract and README updates.
- **T8** — Domain, repository, handler and migration tests.
- **T9** — Web slice `web/src/features/organization` with neighborhood and
  institution lists/details and institution-owned team management, plus its
  routes. Instituciones is a top-level destination with its team pages; Barrios
  stays in the Configuración hub.

## Log

- Implemented `api/internal/organization` with the three identities, their
  lifecycle endpoints and the required institution neighborhood.
- Added permission checks and the auth migrations for existing databases.
- Added OpenAPI paths and schemas, README endpoint/permission/structure notes
  and the migration entry.
- Added the web administration slice: `/neighborhoods`, `/institutions` and
  `/teams/{id}`, with institution detail managing its teams, required
  neighborhood, deactivation and reactivation.
- Instituciones is a main destination at the same level as Resumen; Barrios
  remains under Configuración.
- Tests cover validation, round trips, duplicate team names, list scoping,
  institution reactivation, team deactivation, permission enforcement and the
  legacy-table quarantine; the web navigation test covers the new hub paths.
- Verified `make format`, `make lint` and `make test`, plus `vp build`,
  `vp check` and `vp test` for the web app.

## Known limits

- Team names are compared with SQLite `NOCASE`, which folds ASCII only.
- A single legacy `teams` table can be quarantined automatically; a second one
  needs a manual rename before rerunning the migration.
