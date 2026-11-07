# Adopt the shared GitHub standard

## Specs

- **S1** — From the request: "instala el estandar
  https://github.com/ailuracollective/standards". The workflow to follow is the
  one documented in
  [ailuracollective/standards#31](https://github.com/ailuracollective/standards/issues/31):
  copy the shared artifacts by hand, complete the skeletons, reconcile labels,
  and do not weaken `policy.yml` or restate the organisation conventions.
- **S2** — State before the change: `.github/` holds only `dependabot.yml`,
  `api.yml` and `web.yml`. There is no issue or pull request template, no label
  manifest, no `CONTRACT.yml`, no `CODEOWNERS`, no `.agents/` and no policy
  gate. The remote has the nine GitHub default labels plus the three Dependabot
  labels (`dependencies`, `go`, `javascript`). The repository is private and
  has no repository secrets. `AGENTS.md` already carries sports-specific rules,
  and `api/AGENTS.md` and `web/AGENTS.md` cover their projects.
- **S3** — Copy verbatim into `.github/`: `CONTRACT.yml`, `ISSUE_STANDARD.md`,
  `ISSUE_TEMPLATE/` (7 forms + `config.yml`), `PULL_REQUEST_TEMPLATE/` (12 forms
  + default), `labels.yml`, `workflows/policy.yml`. Copy
  `.agents/organization-conventions.md` verbatim.
- **S4** — Only these files are adapted: `CODEOWNERS` (repository name, real
  paths, one owner with write access), the thirteen `## Verification` blocks
  (evidence prompts for this repository's tests, lint and build, without naming
  commands CI already runs), `AGENTS.md` (organisation template completed with
  the existing sports rules), and `.github/standards.local.yml` (level-1
  extensions for the three Dependabot labels).
- **S5** — Labels are reconciled against the remote: the 26 manifest labels are
  created with `gh label create --force`. The nine GitHub default labels are
  left untouched; the three Dependabot labels are kept and declared as
  extensions so no remote label is undeclared.
- **S6** — The contract validator (`scripts/validate_contract.py`) belongs to
  `ailuracollective/standards` only. It is not copied into this repository and
  no CI job runs it here; the correction is recorded in L2.
- **S7** — There is no release process yet, so the release skeleton is not
  installed; the departure is recorded in `AGENTS.md`. The nine GitHub default
  labels are left untouched. `AILURA_PR_COMPLIANCE_TOKEN` and
  `AILURA_RELEASE_TOKEN` are repository secrets only the repository owner can
  create; the gate is installed verbatim and the token is recorded as a manual
  step.
- **S8** — The policy gate needs `issues: read` to read the linked issue; the
  standard's copy declares only `pull-requests: read` and `contents: read`, so
  the check fails as "issue could not be read". The body-structure check also
  cannot pass on the adoption pull request itself, because the templates do not
  exist at the base ref yet; that is a bootstrap condition, not a defect.

## Tasks

| ID  | S#   | Path                                              | Commit |
| --- | ---- | ------------------------------------------------- | ------ |
| T1  | S3   | `.agents/organization-conventions.md`             | d12a42b |
| T2  | S3   | `.github/CONTRACT.yml`                            | 952bb90 |
| T3  | S3   | `.github/ISSUE_STANDARD.md`, `.github/ISSUE_TEMPLATE/` | 952bb90 |
| T4  | S3/S4 | `.github/PULL_REQUEST_TEMPLATE/`                 | 952bb90 |
| T5  | S3   | `.github/labels.yml`                              | 952bb90 |
| T6  | S4   | `.github/CODEOWNERS`                              | 952bb90 |
| T7  | S3/S4 | `.github/workflows/policy.yml`                   | d61a18a |
| T8  | S6   | n/a — the validator stays in the origin repo    | n/a    |
| T9  | S4   | `AGENTS.md`, `.github/standards.local.yml`        | 952bb90, this commit |
| T10 | S5   | Remote labels                                     | n/a    |
| T11 | S4   | `.github/workflows/ci_api.yml`, `.github/workflows/ci_web.yml` | f4cf2c3 |

## Log

- **L1** — 2026-11-07: request "instala el estandar
  https://github.com/ailuracollective/standards", with
  ailuracollective/standards#31 as the workflow reference.
- **L2** — 2026-11-07: correction from the user — the Python contract validator
  is used only inside `ailuracollective/standards`, never in adopting
  repositories. `scripts/validate_contract.py` and the `.github/workflows/ci.yml`
  job that ran it were removed.
- **L3** — 2026-11-07: the user renamed `api.yml`/`web.yml` to
  `ci_api.yml`/`ci_web.yml` and removed the release placeholder. The copied
  documentation follows that state; the release omission is recorded in
  `AGENTS.md`.
- **L4** — 2026-11-07: the first non-draft policy run
  ([42400718968](https://github.com/ailuracollective/sports/actions/runs/42400718968))
  failed the linked-issue check because the job token lacked `issues: read`,
  and the body-structure check because the templates are not on `main` yet.
  Added `issues: read`; the body-structure failure is expected until the
  artifacts merge.
