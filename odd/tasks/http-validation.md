# HTTP validation migration

## Specs

- **S1** — From the request: migrate and standardize every HTTP input on
  `github.com/go-playground/validator/v10` through Gin's binding and validation
  mechanism, keeping the existing JSON:API error format and public contract.
  Scope: the Go API (`api/`); the web app is unchanged.
- **S2** — Audit result: 29 routes. Three are tooling/health (`/api/health`,
  `/api/docs`, `/api/openapi.yaml`) and take no body, path or query input.
  The other 26 are 8 authentication routes and 18 admin routes. There are 13
  JSON body endpoints, 13 `:id` path endpoints (all admin) and no handler that
  reads query parameters or multipart forms.
- **S3** — Current validation split:
  - JSON:API document shape: `web.Decode`, `DecodeToMany`, `CheckClientID`,
    `CheckDocumentID`, `accessID`; these produce protocol errors (`400`
    `invalid_document`/`invalid_id`/`missing_id`/`invalid_identifier`, `409`
    `type_mismatch`/`id_mismatch`, `404` for an invalid path id).
  - Structural attributes: domain validators (`ValidateRegistration`,
    `ValidateEmail`, `ValidatePassword`, `ValidatePermission`, `ValidateRole`)
    and use cases (`current_password` required, token presence, credential
    handling).
  - Business rules: duplicate email, unknown relationship ids, built-in role
    protection, current-password equality, token lifecycle, account
    enumeration resistance.
- **S4** — Centralize with Gin's shared `binding.Validator`: register the JSON
  tag name function and custom validators once before serving; never register
  per request. Reuse `binding.Validator.Engine()` instead of building a second
  engine.
- **S5** — JSON:API resource documents cannot be decoded by Gin's JSON binder
  because `data.type`, `data.id` and `data.attributes` are mapped by
  `DataDog/jsonapi`. Add `web.BindJSONAPI`: decode with the project decoder,
  run an optional `NormalizeRequest` hook, then validate with the shared
  engine. Relationship documents and `:id` parameters use Gin's
  `ShouldBindJSON`/`ShouldBindUri` directly.
- **S6** — Request structs carry `binding` tags for structural rules:
  required fields, email format, name/description lengths, password byte
  limits, access-name format and optional UUID client ids. Conditional PATCH
  semantics use `omitempty`; create and update documents use separate types so
  an omitted PATCH attribute keeps its current value.
- **S7** — Custom validators: `accessname` (the domain's permission/role naming
  pattern, which no built-in covers) and `minbytes`/`maxbytes` (bcrypt password
  limits are byte-based, while validator's `min`/`max` count runes). They are
  stateless, registered once and unit-tested.
- **S8** — Normalization: `web.RequestValidationError` converts
  `validator.ValidationErrors` into the existing JSON:API
  `invalid_attribute` 422 documents, using JSON field names and source
  pointers. Client-id UUID failures keep `400 invalid_id`; missing PATCH
  document ids keep `400 missing_id`. No internal error text is exposed.
- **S9** — Preserve behavior:
  - Login still answers `401 invalid_credentials` for empty/malformed
    credentials; it has no attribute tags because any credential failure must
    look identical to avoid account enumeration.
  - A missing reset token remains the application's `400 invalid_reset_token`
    (token semantics), while a weak new password is a structural 422.
  - Business validations in domain/usecase/repository layers stay in place;
    HTTP tags mirror only structural constraints and are not the authority.
  - JSON:API protocol errors keep their existing statuses and codes.
- **S10** — Tests: unit tests for validator configuration, custom validators,
  nested/collection support and error normalization; HTTP tests for each
  request family, invalid path ids, relationship documents, password reset and
  change, normalization, and that invalid input does not reach business code.
- **S11** — Documentation: API README validation section, agent guide rules,
  ODD log and final report. OpenAPI changes only if a response description
  becomes inaccurate; no route or schema contract change is intended.

## Tasks

- **T1** — ODD record and Engram mirror. ✅.
- **T2** — `web.ConfigureValidator`, the extensible `Rule` registry,
  `BindJSONAPI`, `RequestValidationError` and `PathID`; core `clientid`,
  `documentid`, `minbytes` and `maxbytes` rules. ✅ (working tree)
  (`internal/platform/web/validation*.go`, `request.go`).
- **T3** — Auth request schemas, normalization hooks, handler migration and the
  feature-owned `accessname` rule. ✅ (working tree)
  (`internal/auth/adapter/requests/{auth,rules}.go`,
  `internal/auth/adapter/handler.go`).
- **T4** — Access request schemas, PATCH ID binding, relationship document
  binding with preserved error mapping. ✅ (working tree)
  (`internal/auth/adapter/requests/access.go`,
  `internal/auth/adapter/access_handler.go`, `web/request.go`).
- **T5** — Unit tests for validators/errors; HTTP tests for all input families.
  ✅ (working tree) (`web/validation_test.go`, `web/request_test.go`,
  `auth/adapter/requests/*_test.go`, `auth/adapter/validation_test.go`).
- **T6** — Docs and dependency directness (`validator/v10` already in graph).
  ✅ (`api/README.md`, `api/AGENTS.md`, `api/go.mod`).
- **T7** — `make format`, `make lint`, `make test`, race tests and RDD review.
  ✅ verified below.

## Log

- **L1** — Original request (Spanish): migrate and standardize all HTTP input
  validation with go-playground/validator and Gin, audit all endpoints, keep
  business rules in their layers, preserve API behavior and test everything.
- **L2** — Implementation decisions:
  - JSON:API resource documents use `web.BindJSONAPI` because Gin's JSON binder
    cannot map `data.attributes`; it decodes with the project decoder, runs
    `NormalizeRequest` and then validates with Gin's shared engine.
  - `NormalizeRequest` preserves the existing trim/lowercase behavior before
    validation. Without it, an email with surrounding spaces or an uppercase
    access name would newly fail the `email`/`accessname` tags even though the
    domain accepts them.
  - PATCH documents decode, check `CheckDocumentID`, then validate attributes.
    This keeps the existing precedence: `400 missing_id`/`409 id_mismatch` win
    over attribute `422`s, as they did before the migration.
  - Relationship documents use `ShouldBindJSON` with `required,max=100,dive` and
    map validator failures back to the existing `400 invalid_document`,
    `409 type_mismatch` and `400 invalid_identifier` responses. Size errors
    still win over type errors, and type errors over missing ids.
  - The validator is registry-driven. `web.Rule` owns its tag, validator,
    public message and optional `ErrorSpec`; `web.RegisterRule` adds it before
    `ConfigureValidator`. The translator has no per-tag switch and no
    field-name special cases, so a new rule does not edit validation_errors.go.
    `clientid` and `documentid` are protocol rules with their own 400
    errors; `minbytes` and `maxbytes` are generic rules. The auth vertical owns
    `accessname` in `adapter/requests/rules.go`, which keeps the platform
    package free of feature-specific naming rules. Request schemas live in the
    same folder, split by resource family (`auth.go`, `access.go`), instead of
    in handler files. All rules are registered once, stateless and safe for
    concurrent validation.
  - Login body structuring still has no attribute tags: every credential
    failure returns `401 invalid_credentials`. Reset token presence remains a
    use-case rule because a missing token has always returned `400
    invalid_reset_token`. Both exceptions are documented in the README and
    agent guide.
  - No domain, use case or repository validation was removed. HTTP tags mirror
    structural rules only; the domain remains authoritative.
- **L3** — Verification:
  - Audit: 29 routes; 13 JSON body endpoints, 13 `:id` path endpoints, 0 query
    or multipart inputs; 3 tooling/health endpoints with no input.
  - `make format`, `make lint` and `make test` from the repo root pass.
  - `go test -race ./internal/platform/web ./internal/auth/adapter` passes.
  - Existing endpoint tests still pass, including JSON:API protocol errors,
    login credential failures, password recovery, permissions/roles CRUD and
    relationship assignment.
  - New tests cover required/optional fields, wrong JSON types, email and
    password limits, byte-vs-rune limits, custom access names, the rule
    registry (duplicates and incomplete rules), nested structs, slices and
    maps, client/document ids, path ids, relationship documents, normalization,
    and that invalid input does not create accounts or mutate grants.
  - The local commits created during implementation were reset at the user's
    request; the complete change remains uncommitted in the working tree for
    review. The RDD receipts that referenced those commits no longer describe
    the branch.
- **L4** — Limitations/observations:
  - No production endpoint accepts query parameters, forms or multipart input,
    so there was nothing to bind there.
  - `web.Negotiate` (Content-Type/Accept checks) exists but was already unused;
    wiring it would introduce new `415`/`406` responses and was left out of
    scope.
  - Production JSON:API inputs are flat attribute documents; nested/collection
    support is covered by validator tests and the relationship slice binding.
    Nested attribute source pointers are not used by any current endpoint.
  - The OpenAPI document needs no schema change because every status/code
    contract was preserved; response descriptions already cover the existing
    validation errors.
