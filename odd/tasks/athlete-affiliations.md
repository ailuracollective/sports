# Athletes and institutional affiliation history

## Specs

- **S1** — Issue #127, "feat: manage athletes and institutional affiliation
  history":
  > The MVP must identify athletes independently from teams and track their
  > institutional affiliation over time.
- **S2** — Goal, verbatim:
  > Authorized staff can register athletes and review auditable institutional
  > affiliation periods.
- **S3** — Scope, verbatim:
  > Manage athlete identity and relevant sporting attributes.
  > Maintain non-overlapping primary institutional affiliation history and
  > authorized changes.
  > Support season reference-date age classification without assuming today's
  > age.
- **S4** — Acceptance criteria, verbatim:
  > One athlete identity can be reused across seasons.
  > An athlete has at most one active primary institution affiliation at any
  > instant.
  > Historical affiliations remain available after a change; permissions, tests
  > and documentation cover the behavior.
- **S5** — Decisions:
  - One slice, `internal/athlete`, owns `athletes` and
    `athlete_affiliations`, mirroring the vertical slices of the other
    identities. The web slice `web/src/features/athletes` is the frontend
    companion delivered here; #135 owns the remaining MVP screens.
  - The athlete identity also stores one unique document number and a
    `foreigner` flag. The document is required on every write; the flag marks a
    passport or other foreign document instead of a national cédula.
  - Dates use shadcn's composite date picker (popover trigger plus calendar),
    not a native date input, in the athlete, affiliation and batch forms.
  - Batch registration creates several new athletes, affiliates each one to the
    team's institution and adds them to the team roster in one request. It is
    not atomic; a mid-batch failure leaves the entries created before it.
  - The team detail shows the current roster from `team_athletes`. Membership is
    add-only and has no effective period yet.
  - The athlete id is the stable identity reused across seasons. The name and
    birth date are mutable; birth date is a calendar date, never an age.
  - `AgeAt(birthDate, referenceDate)` classifies an athlete against an explicit
    reference date, so a season never gets today's age by accident.
  - Every affiliation is the primary affiliation. Periods are inclusive dates;
    opening a new period closes the previous one the day before the new start.
  - The use case requires an existing active institution. The adapter owns the
    institution lifecycle lookup, so the slice never imports another feature's
    internals.
  - Overlap with closed history is checked inside the assignment transaction;
    a partial unique index keeps at most one open period per athlete. SQLite has
    no range-exclusion constraint.
  - A closed period is immutable history: `end` only closes an open period, and
    a second end is a conflict. Affiliations are never deleted.
  - Permissions are `athletes.read`, `athletes.create`, `athletes.update` and
    `athletes.affiliations.manage`, seeded and granted to `admin` by auth
    migration `20260122000000`.

## Tasks

- **T1** — Domain entities, date parsing, `AgeAt`, athlete and period
  validation.
- **T2** — Migration `20260121000000_create_athletes` with the partial unique
  open-period index and the history indexes.
- **T3** — Bun repositories for athletes and affiliation periods, including the
  transactional assignment and the institution lifecycle lookup.
- **T4** — Use cases for create, list, get and update; assign, list history and
  end period.
- **T5** — JSON:API handlers, routes and request schemas behind named
  permissions.
- **T6** — Auth permission catalog, migration and admin grants.
- **T7** — Composition root wiring, OpenAPI contract and README updates.
- **T8** — Domain, repository, handler, migration and permission-migration
  tests.
- **T9** — Web slice `web/src/features/athletes` with the athlete list, detail
  and affiliation history, plus its routes and the top-level Deportistas
  destination.
- **T10** — Migration `20260123000000_add_athlete_document` with the unique
  document index, plus the domain, API and form fields for the document number
  and foreigner flag.
- **T11** — Batch registration endpoint, the team roster table and endpoint, and
  the team-page dialog and roster table.
- **T12** — Shared shadcn date picker used by the athlete, affiliation and batch
  forms.

## Log

- Implemented `api/internal/athlete` with stable athlete identities, calendar
  birth dates and reference-date age classification.
- Added the affiliation period history with a partial unique index for the open
  period and a transactional close-then-open assignment.
- Added permission-protected JSON:API routes, the auth migration and the
  OpenAPI paths/schemas.
- Added the web administration slice: `/athletes` and `/athletes/{id}`, with
  create/edit, changing institution, ending an affiliation and the period
  history. Deportistas is a top-level destination alongside Instituciones, not
  a Configuración page.
- Added the document number and foreigner flag to the athlete identity, with a
  unique partial index and API/UI validation.
- Added `POST /api/admin/athletes/batch` and the team-page "Alta en tanda"
  dialog, which creates several athletes, affiliates them to the team's
  institution and adds them to the team roster.
- Added `team_athletes` and `GET /api/admin/teams/{id}/athletes`; the team detail
  now shows the current squad with filters, sorting and paging.
- Replaced native date inputs with the shared shadcn composite date picker.
- Polished the athlete flow: contextual affiliation title, current institution
  excluded from the change list, es-ES calendar dates, default dates and
  birth/end date limits, and a partial-batch warning that points to the list.
- Tests cover age at a reference date, date validation, period closure,
  overlap rejection, one-open-period enforcement, history listing, ending a
  period, inactive institutions and permission enforcement.
- Verified with `make format`, `make lint`, `make test`, `vp check`,
  `vp test` and `vp build`.

## Known limits

- Every affiliation is primary; non-primary affiliations are out of scope until
  a later feature needs them.
- Overlap with closed history is enforced by the adapter transaction, not by a
  database range constraint; a concurrent writer on a server database would
  need a stronger constraint at that point.
- The list page shows the birth date only. The season reference date that
  turns it into an age category arrives with #128; the UI never substitutes
  today's date for it.
- Batch registration is not atomic, so a failure after some entries were
  created leaves them stored.
- Team roster membership is add-only and has no effective period; transfers and
  historical rosters arrive with #129.
