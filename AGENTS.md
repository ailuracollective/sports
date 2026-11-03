# Sports — agent guide

Monorepo with one API and one web app. Work on one project per task and follow
its guide:

- `api/` — Go API (Cloud Run functions). Read `api/AGENTS.md`.
- `web/` — TanStack Start app (Cloudflare Workers). Read `web/AGENTS.md`.

## Repo-wide rules

- Write everything in English: code, comments, docs and commit messages.
- Use the Makefile targets, not ad-hoc commands: `make dev`, `make build`,
  `make test`, `make lint`, `make format`.
- `make format` and `make lint` must pass; the `pre-commit` hook runs both.
- Keep each change in its project. Touch the root `Makefile`, workflows or
  workspace files only when the task is repo-wide.
- Respect each project's architecture; do not move code across layers.

## Layout

```
api/                    Go API (README.md, AGENTS.md)
web/                    TanStack Start app (README.md, AGENTS.md)
Makefile                repo commands (delegates to api/ and web/)
pnpm-workspace.yaml     pnpm workspace + Vite+ version catalog
.github/workflows/      CI (api.yml: Go; web.yml: Vite+)
.vite-hooks/            git hooks managed by Vite+
commitlint.config.mjs   Conventional Commits rules
```

## Commands

```bash
pnpm install   # workspace dependencies and git hooks
make dev       # web on :3000 + API on :8080
make build     # web dist + api/bin/sports-api
make test      # Vitest (web) + go test ./... (api)
make lint      # oxlint/types (web) + go vet (api)
make format    # oxfmt (web) + gofmt -w (api)
```

`make test`, `make lint` and `make format` run both sides even if one fails and
exit non-zero if any failed.
