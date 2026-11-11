# Provider-neutral GCP persistent disk contract

Issue: (design task) — `feat: introduce provider-neutral GCP persistent disk contract`.

## Specs

- **S1** — `internal/platform/disk` exposes the provider-neutral disk contract:
  `Manager` with `Create`, `Get`, `Delete`, `List` and `Resize`, plus `Disk`,
  `CreateRequest` and typed errors. Callers never import a GCP client (issue
  Scope, acceptance 1).
- **S2** — `ValidateCreateRequest` / `ValidateResize` reject malformed requests
  with `ErrInvalidDisk` before a provider is contacted: empty name/zone, size
  below the minimum, unknown disk type, invalid labels (acceptance 2).
- **S3** — Provider failures are classified: `ErrNotFound`, `ErrAlreadyExists`,
  `ErrUnavailable` for transient failures, `ErrConflict` for optimistic
  conflicts (e.g. resize while creating). A cancelled or expired context returns
  an error matching `ctx.Err()` (acceptance 2 and 3).
- **S4** — A nil error means the provider accepted the operation. `Manager`
  never claims the disk is attached or mounted; attachment is a separate concern.
- **S5** — The GCP implementation lives in `internal/platform/disk/gcp`, the
  only package that imports the Compute client. It validates its configuration
  in `New`, so a typo fails startup. The contract stays separate from any
  queue, retry or snapshot layer.
- **S6** — An in-memory `Manager` in `internal/platform/disk/memory` records
  disks so tests assert on what a caller built without a network or GCP.
- **S7** — Unit tests cover validation, create/get/delete/list/resize, not
  found, already exists, conflict, context cancellation and concurrent use.
- **S8** — `api/README.md` documents the contract and `api/AGENTS.md` lists the
  new platform package. Local development uses floci-gcp
  (https://github.com/floci-io/floci-gcp) as the GCP emulator, pointing the
  GCP adapter at `http://localhost:4588` (MiniSky is an alternative).

## Tasks

| ID  | S#     | Path                                              | Commit  |
| --- | ------ | ------------------------------------------------- | ------- |
| T1  | S1-S4  | `api/internal/platform/disk/disk.go` + test        | pending |
| T2  | S5-S7  | `api/internal/platform/disk/memory/` + test         | pending |
| T3  | S8     | `api/README.md`, `api/AGENTS.md`                   | pending |

## Log

- **L1** — Original request (Spanish): "usando odd con tdd diseña una abstracion
  para un disco de gcp, busca en internet el simulador de discos de gcp en
  local". Local simulators found: floci-gcp (floci-io/floci-gcp) on port 4588,
  which emulates zonal disks (insert/get/list/aggregatedList/delete/resize/
  update/setLabels) — recommended for disk work; and MiniSky
  (qamarudeenm/minisky) on `http://localhost:8080/compute/v1/` for VM-level
  behaviour.
- **L2** — Scope: contract plus in-memory adapter plus tests and docs. The GCP
  adapter is deferred (no GCP SDK dependency yet); the contract is shaped so it
  can be pointed at MiniSky.
- **L3** — Verification: `make format`, `make lint`, `make test`.