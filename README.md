# Sports

Monorepo with a Go API for Cloud Run functions (GCP) and a TanStack Start web app
for Cloudflare Workers.

```
api/                    Go API — see api/README.md
web/                    TanStack Start app — see web/README.md
Makefile                repo commands (delegates to api/ and web/)
pnpm-workspace.yaml     pnpm workspace + Vite+ version catalog
.github/                issue/PR standard, policy gate and CI workflows
.agents/                organisation conventions (copied by hand)
.github/dependabot.yml  dependency update PRs (gomod, npm, GitHub Actions)
.vite-hooks/            git hooks managed by Vite+
commitlint.config.mjs   Conventional Commits rules
AGENTS.md               agent guide; api/AGENTS.md and web/AGENTS.md per project
```

Issues and pull requests follow the organisation standard copied into
`.github/` from [ailuracollective/standards](https://github.com/ailuracollective/standards).
`AGENTS.md` links the conventions and records this repository's departures.

## Requirements

- Go 1.25+
- Node 22.18+ / 24.11+ / 26+
- pnpm 12 (`corepack enable` or `npm i -g pnpm`)
- Air for API live reload: `go install github.com/air-verse/air@latest`
- Docker with Compose (optional) for the local Valkey cache

## Quick start

```bash
pnpm install         # workspace dependencies + git hooks
docker compose -f api/compose.yaml up -d valkey   # local cache
make dev             # web on :3000 + API on :8080, both with live reload
```

`make dev` starts both servers and stops them together on exit (Ctrl-C). The API
reloads with Air when a `.go` or `.env` file changes; the web app uses Vite HMR.
Run one side with `make dev-web` or `make dev-api`. The API takes `FUNCTION` and
`PORT` as variables: `make dev PORT=8081`,
`make dev-api FUNCTION=Health PORT=8081`.

Local configuration is copied from the examples:

```bash
cp web/.env.example web/.env   # VITE_API_URL
cp api/.env.example api/.env   # CORS
```

## Commands

```bash
make build           # web dist + api/bin/sports-api
make test            # Vitest (web) + go test ./... (API)
make lint            # oxlint/types (web) + go vet (API)
make format          # oxfmt (web) + gofmt -w (API)
```

Each target runs both sides even if one fails and exits non-zero if any failed.

## Git hooks and CI

Hooks install with `pnpm install` (Vite+ `vp config`): `commit-msg` validates
Conventional Commits with commitlint, and `pre-commit` runs `make format` and
`make lint`. If formatting changes files, re-add them with `git add` before
retrying.

CI runs the same per project: `.github/workflows/ci_api.yml` (`gofmt`, `go vet`,
`go test`, and the cache integration suite with `-race` against a Valkey
service container) and `.github/workflows/ci_web.yml` (`vp check`, `vp test`,
`vp build`).

## Projects

- `api/README.md` — Go API: configuration, endpoints, architecture, tests.
- `web/README.md` — web app: stack, routes, environment, build.

## Notes

- There is no deploy yet: neither to Cloud Run nor Workers. When the time comes,
  it will be added as a `make` target (`gcloud run deploy` for the API,
  `wrangler deploy` for the web app) and documented here.
- Everything in the repo is written in English: code, comments, docs and commit
  messages.
- The API persists with [Bun](https://bun.uptrace.dev) on SQLite; the DSN comes
  from `DATABASE_URL` (default `file:sports.db`).
- The API cache is [Valkey](https://valkey.io). `api/compose.yaml` runs it
  locally with a loopback-only port and no persistence; the API degrades to
  cache misses when it is unavailable (`CACHE_FAIL_OPEN=true`). See
  `api/README.md` for configuration and `make -C api test-cache` for the
  integration suite.
- The `vite` and `vite-plus` versions live in the `pnpm-workspace.yaml` catalog;
  `vite` is an alias of `@voidzero-dev/vite-plus-core`, so the whole stack shares
  a single Vite.
