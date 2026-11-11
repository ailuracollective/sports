# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Federation and association staff who maintain one official sports catalog: the
disciplines and their modalities, the capabilities a ruleset can declare, and the
versioned rulesets themselves. They work in Spanish, in a browser back-office,
usually on desktop, alongside the federation's official regulations.

The API's other consumers are internal federation systems, which read the
published catalog and rulesets instead of keeping their own copies.

## Product Purpose

The product is the federation's canonical source of truth for sports disciplines
and their official rulesets: one place where staff define a discipline, its
modalities, and each ruleset revision, and let internal systems consume the
published version.

Success means staff publish a ruleset revision once and every internal system
agrees on which revision is official, without emailing documents or duplicating
the catalog.

## Positioning

Three mechanisms held together, which is what a neighboring product would have
to reproduce, not copy in part:

- a single canonical catalog of disciplines, modalities and capabilities;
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
- User-facing UI copy is Spanish; code, comments, docs and commit messages are
  English.

Open product decisions, not invented here:

- "Sports" is a working name; the palette and shell come from the pinned
  reference, but no logo, type licence or identity assets exist yet.
- The federation context is described generically: no organization, country or
  specific governing body has been confirmed.
- No external (non-federation) API consumers, public site or athlete-facing
  surface has been decided.

## Brand Commitments

- Product name: "Sports" (working name, may change).
- Staff-facing UI copy is Spanish; everything else is English.
- The visual world follows a user-pinned reference (the Finexy dashboard): warm
  grey ground, white frame and panels, black capsules, orange mark. No logo file,
  type licence or brand assets exist; the mark is an icon tile rendered in code.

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

1. One canonical record: a discipline, modality or ruleset revision has exactly
   one owner and one official version; integrations read it, never copy it.
2. History is preserved: published revisions are immutable, deactivation
   replaces deletion, and every revision says what it was validated against.
3. Authorization is explicit: every admin capability is a named permission, and
   the server -- not the navigation -- decides what is allowed.
4. The contract is the product: the OpenAPI document and JSON:API responses are
   what internal systems integrate with, so they change deliberately and
   together with the code.
5. Staff tools stay out of the way: Spanish, dense, scannable admin pages that
   surface the real API state, including errors and `403`s, instead of hiding it.
