# AGENTS.md — instructions for agents working in this repository

Sports is a monorepo with a Go API for Cloud Run functions and a TanStack Start
web app for Cloudflare Workers. This file is for agents and contributors working
anywhere in it; `api/AGENTS.md` and `web/AGENTS.md` cover their projects.

---

## Organization standards

**Mandatory. Read it before anything else in this file.**

The organisation's conventions live in
[.agents/organization-conventions.md](.agents/organization-conventions.md), not
in this file. The link is mandatory and applies to every repository in the
organisation. Do not paste them here or restate them from memory — if a rule is
not in that file, it is not an organisation rule.

If it is not there, search the whole repository before concluding it is absent;
use it where you find it and record the path in § Additional references. If it
is not in the repository at all, stop and say so — do not reconstruct it.

Organisation standards apply here unless this repository documents a specific
exception, in § Repository-specific conventions, carrying the reason it was
taken. An exception nobody wrote down is not an exception.

---

## Defaults

The repository ships with the standard and its gate. Link them, do not restate
them:

- [.agents/organization-conventions.md](.agents/organization-conventions.md) — mandatory.
- [.github/workflows/policy.yml](.github/workflows/policy.yml) — the gate; complete and intact.
- [.github/CONTRACT.yml](.github/CONTRACT.yml) — the canonical issue and PR contract; the source of truth.
- [.github/ISSUE_STANDARD.md](.github/ISSUE_STANDARD.md),
  [.github/ISSUE_TEMPLATE/](.github/ISSUE_TEMPLATE/),
  [.github/PULL_REQUEST_TEMPLATE/](.github/PULL_REQUEST_TEMPLATE/),
  [.github/labels.yml](.github/labels.yml),
  [.github/CODEOWNERS](.github/CODEOWNERS) — the standard artifacts.
- [.github/standards.local.yml](.github/standards.local.yml) — the declared deviations.

## Repository scope

The repository is a monorepo. Work on one project per task and follow its guide:

- `api/` — Go API. Read [api/AGENTS.md](api/AGENTS.md).
- `web/` — TanStack Start app. Read [web/AGENTS.md](web/AGENTS.md).

Root files are repo-wide: `Makefile`, `pnpm-workspace.yaml`, `package.json`,
`commitlint.config.mjs`, `.vite-hooks/` and `.github/`. Touch them only when the
task is repo-wide. `web/src/routeTree.gen.ts` is generated; never edit it.

## Repository context

Sports has two deployables:

- `api/` — Go 1.26 HTTP API (Gin + Functions Framework) built as Clean
  Architecture vertical slices under `internal/<domain>/`, with Bun on SQLite and
  a Valkey cache. It deploys to Cloud Run functions.
- `web/` — TanStack Start + React 19 app on Cloudflare Workers, built with the
  Vite+ toolchain (`vp`), organized as vertical slices under
  `web/src/features/<domain>/` with thin URL adapters in `web/src/routes/`.

The root `Makefile` delegates to both projects, and `pnpm-workspace.yaml` holds
the workspace and the Vite+ version catalog. There is no deploy yet.

```
api/                    Go API (README.md, AGENTS.md)
web/                    TanStack Start app (README.md, AGENTS.md)
Makefile                repo commands (delegates to api/ and web/)
pnpm-workspace.yaml     pnpm workspace + Vite+ version catalog
.github/workflows/      CI (ci_api.yml: Go; ci_web.yml: Vite+; policy.yml: gate)
.vite-hooks/            git hooks managed by Vite+
commitlint.config.mjs   Conventional Commits rules
```

## Repository-specific conventions

- Use the Makefile targets, not ad-hoc commands: `make dev`, `make build`,
  `make test`, `make lint`, `make format`.
- Respect each project's architecture; do not move code across layers. The
  project guides own their rules.
- CI is split per project: `.github/workflows/ci_api.yml` runs the Go checks and
  `.github/workflows/ci_web.yml` runs the web checks. There is no separate
  `ci.yml`: the shared standard's contract validator is a tool of
  `ailuracollective/standards` and is not copied into adopting repositories.
- Release automation is not installed because this repository has nothing to
  release yet. Copy the skeleton from the standard when it does, and keep the
  release pull requests exempt by head ref only.
- The Dependabot labels (`dependencies`, `go`, `javascript`) predate the shared
  manifest. They are declared as level-1 extensions in
  [.github/standards.local.yml](.github/standards.local.yml) instead of editing
  `labels.yml`.
- Everything is written in English: code, comments, docs and commit messages.
  The exception is user-facing UI copy in `web/`, which is Spanish.

## Development instructions

From the repository root:

```bash
pnpm install                                       # dependencies + git hooks
cp web/.env.example web/.env                       # VITE_API_URL
cp api/.env.example api/.env                       # CORS
docker compose -f api/compose.yaml up -d valkey    # optional local cache
make dev                                           # web :3000 + API :8080
```

`make dev` starts both servers and stops them together. Run one side with
`make dev-web` or `make dev-api`. Air reloads the API on `.go`/`.env` changes;
Vite HMR reloads the web app.

Requirements: Go 1.26+, Node 22.18+/24.11+/26+, pnpm 12, Air for API live reload,
and Docker with Compose for Valkey.

## Testing and validation

Run from the repository root:

```bash
make format
make lint
make test
```

`make format` runs oxfmt and gofmt, `make lint` runs oxlint/types and go vet,
and `make test` runs Vitest and `go test ./...`.

`make format`, `make lint`, `make test` and the pre-commit hook run both sides
even if one fails and exit non-zero if any failed. `pre-commit` runs
`make format` and `make lint`; re-add files if formatting changed them.

## Git and pull requests

Follow the organisation conventions. This repository adds:

- The `commit-msg` hook validates Conventional Commits with commitlint; the
  `pre-commit` hook runs `make format` and `make lint`.
- Pull-request bodies come from `.github/PULL_REQUEST_TEMPLATE/`, resolved from
  the title type; the `## Verification` block asks for evidence, not a plan.
- `.github/CODEOWNERS` names `@SiddharthaGF`. Branch protection is not available
  for this private repository on its current plan, so the code-owner review is
  configured but not enforced by GitHub yet; request the review by hand.
- Agents open pull requests as drafts.

## Documentation

- `README.md` (root), `api/README.md` and `web/README.md` document behavior and
  configuration. `api/AGENTS.md` and `web/AGENTS.md` document the project rules.
- `odd/tasks/<feature>.md` records the spec, tasks and log of a large change.
- "Documented" means the matching README and the ODD task log are updated in the
  same change. Do not edit a generated changelog by hand.
- Do not put repository-specific commands in the shared `.github/` templates.

## Additional references

- [README.md](README.md) — setup, commands and project map.
- [api/AGENTS.md](api/AGENTS.md), [web/AGENTS.md](web/AGENTS.md) — project rules.
- [.github/CONTRACT.yml](.github/CONTRACT.yml) — the canonical issue and PR
  contract.
- [.agents/organization-conventions.md](.agents/organization-conventions.md) —
  the mandatory organisation rules.
- `https://github.com/ailuracollective/standards` — the origin of the standard;
  copies are made by hand.

## Completion requirements

A repository's `AGENTS.md` is **valid** when every line below holds. This is the
baseline contract, not a placeholder: it is not deleted when the file is
completed.

- [ ] No `TODO` marker remains anywhere in the file.
- [ ] The organisation conventions reference resolves — either
      `.agents/organization-conventions.md` exists, or the path it was found at
      is recorded in § Additional references.
- [ ] Every file this document links to exists in this repository, at the path
      given.
- [ ] Every section above says something true of this repository, and nothing
      still says something that was only true of the template.
- [ ] Every departure from the organisation standards appears in
      § Repository-specific conventions with a reason.
- [ ] The commands in § Development instructions and § Testing and validation
      run in this repository exactly as written.

Check them by hand:

```sh
# 1. no unresolved placeholders
grep -n 'TODO' AGENTS.md                                    # expect no output

# 2. the organisation reference resolves, from any directory
git ls-files --full-name | grep -E '(^|/)organization-conventions\.md$'

# 3. every linked path exists
grep -oE '\]\([^)]+\)' AGENTS.md | tr -d ']()' | while read -r p; do
  [ -e "${p%%#*}" ] || echo "MISSING: $p"
done
```

This repository's definition of done:

- `make format`, `make lint` and `make test` pass.
- Commit messages follow Conventional Commits.
