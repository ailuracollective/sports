# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Federation and association staff who run the competition year: they register
players, keep team rosters current, and organize seasons, championships and the
competitions that pin a published ruleset. They work in Spanish, in a browser
back-office, usually on desktop, alongside the federation's official
regulations.

The API's other consumers are internal federation systems, which read the
published catalog and rulesets instead of keeping their own copies.

## Product Purpose

The product is the federation's working registry for championships, teams and
players, with the discipline and ruleset catalog that governs them: one place
where staff open a season, group its competitions, register an athlete once,
affiliate them to a club and add them to a roster, and pin each competition to
an immutable published ruleset revision.

Success means a staff member can answer "what is competing, who is in each
roster, and which ruleset governs this competition" from the dashboard, without
emailing documents or reconciling spreadsheets.

## Positioning

Four mechanisms held together, which is what a neighboring product would have to
reproduce, not copy in part:

- a single canonical registry of seasons, championships, competitions, teams and
  athlete identities;
- roster and affiliation history that keeps one identity across seasons and one
  open affiliation at a time;
- a governed ruleset lifecycle with immutable revisions: draft, validated,
  published, superseded, with every revision recording the capability version it
  was validated against;
- fine-grained access control over that shared data, with named permissions,
  roles and direct grants resolved per request.

## Operating Context

- The web app (`web/`) is the staff client; the Go API (`api/`) is the product
  other federation systems integrate with.
- Both live in one monorepo and run together in development (`make dev`).
- Staff authenticate with email, name and password; accounts, roles and
  permissions are administered in the same panel.
- The dashboard is the daily start list: season counts, championships, recent
  registrations, roster size by institution and the few records that need a
  decision.
- Seasons group championships; a championship groups competitions; a competition
  pins one modality and one published ruleset revision and may carry a JSON
  policy.
- Teams belong to an institution and have a current roster; an athlete has one
  stable identity, one open affiliation at a time and an affiliation history.
- Rulesets are created per modality, edited as drafts, validated against the
  capability registry, then published and superseded; published revisions are
  immutable snapshots.
- The API reference (`GET /api/docs`, Scalar, and `GET /api/openapi.yaml`) is
  served by the API itself and is the reference internal integrators read.
- There is no deploy yet for either side; the values above describe the local
  and intended operating model.

## Capabilities and Constraints

Confirmed functionality:

- Email/password registration, login, refresh with rotation, logout, password
  forgot/reset/change; access tokens are JWTs, refresh tokens rotate.
- Accounts, roles and permissions administration following the Spatie
  laravel-permission model; effective permissions are direct grants plus role
  grants, resolved on every request. No permissions endpoint exists, so admin
  pages surface `403` instead of hiding navigation.
- Discipline catalog (built-in and custom sources, unique immutable codes, safe
  deactivation) and modalities under a discipline.
- Seasons with an age reference date; championships inside a season; competitions
  pinned to a modality and a published ruleset revision, with an optional JSON
  policy. The competition list carries its modality and ruleset labels.
- Global reads for teams (institution name and roster size), championships
  across seasons (with a competition count) and athletes (current institution
  and team, plus filters by institution, team and open affiliation).
- Athlete identity stores first name, last name, document number, foreigner
  flag, birth date and any files attached to the record. Team records store
  their crest in the same media table.
- Files live in a private GCS bucket and the metadata lives in a generic `media`
  table (polymorphic owner, collection, path, MIME, size, dimensions). The API
  signs short-lived upload/download URLs and the browser talks to the bucket
  directly; the API never proxies image bytes.
- Before uploading, the browser normalizes an image to a WebP: a 384×512
  portrait crop for player photos and a 512×512 transparent fit for crests. This
  strips EXIF (including GPS), cuts a phone photo from megabytes to tens of
  kilobytes and keeps the upload deterministic. The API verifies the stored
  header and rejects anything that is not a 3:4 portrait (photo) or a square
  (crest) JPEG, PNG or WebP between 128 and 2048 pixels.
- Each season can define a maximum juvenile age. The player profile computes
  age on that season's reference date and shows whether the player is juvenile;
  the value is not stored on the athlete.
- Capability registry with versions; a ruleset revision stores the capability
  version it was validated against.
- Versioned rulesets: create, update draft, validate, publish, return to draft,
  supersede, and list transitions.
- Admin mutations on permission and role create/delete require an
  `Idempotency-Key`.

Constraints and known limits, documented in the READMEs:

- No deploy target exists for the API or the web app.
- Session tokens live in `localStorage`; an XSS on the origin can read them, and
  moving to `HttpOnly` cookies behind a BFF is a documented prerequisite before
  exposing sensitive data.
- SQLite is single-writer and the default file is per instance; multi-instance
  deployments need a shared server database.
- The rate limiter is in memory and per process unless the shared Valkey limiter
  is used; the cache is fail-open by default.
- The OpenAPI contract is hand-maintained and must change with the endpoints.
- Media uploads need a private bucket and a service-account key; without
  `MEDIA_BUCKET` the upload actions report that storage is unavailable.
- Images are stored as uploaded; the API does not crop or resize them.
- User-facing UI copy is Spanish; code, comments, docs and commit messages are
  English.

Open product decisions, not invented here:

- "Sports" is a working name; the palette and shell are the Dorsal design
  system, but no logo, type licence or identity assets exist yet.
- The federation context is described generically: no organization, country or
  specific governing body has been confirmed.
- No external (non-federation) API consumers, public site or athlete-facing
  surface has been decided.
- Championship team registration, results, fixtures and standings are not part
  of the model yet; the registry covers the championship structure and its
  ruleset pinning, not sporting results.

## Brand Commitments

- Product name: "Sports" (working name, may change).
- Staff-facing UI copy is Spanish; everything else is English.
- The visual world is Dorsal: chalk ground, paper panels, near-black ink bar,
  track-red mark, lane-yellow active edge, Barlow Condensed display and Barlow
  body. No logo file, type licence or brand assets exist; the mark is an icon
  tile rendered in code.

## Evidence on Hand

- Working API and web app in this repository: routes under `api/internal/`,
  admin pages under `web/src/routes/_app/`.
- Hand-maintained contract: `api/internal/docs/openapi.yaml`, rendered at
  `GET /api/docs`.
- Decision records and specs under `odd/tasks/` (for example
  `discipline-catalog.md`, `discipline-rulesets.md`, `rbac.md`, `permissions.md`).
- No real federation catalog data, official regulation documents, testimonials,
  case studies, usage metrics or press exist in the repository. Future work must
  not fabricate them.

## Product Principles

1. One canonical record: a season, championship, team or athlete has exactly one
   owner, and a competition has exactly one pinned ruleset revision;
   integrations read it, never copy it.
2. History is preserved: published revisions are immutable, deactivation
   replaces deletion, affiliations close instead of disappearing, and every
   revision says what it was validated against.
3. The core three first: championships, teams and players lead the navigation;
   rulesets, catalogs, access and system status support them.
4. Authorization is explicit: every admin capability is a named permission, and
   the server -- not the navigation -- decides what is allowed.
5. The contract is the product: the OpenAPI document and JSON:API responses are
   what internal systems integrate with, so they change deliberately and
   together with the code.
6. Staff tools stay out of the way: Spanish, dense, scannable admin pages that
   surface the real API state, including errors and `403`s, instead of hiding it.
