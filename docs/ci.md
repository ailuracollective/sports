# Selective continuous integration

The API and Web workflows run on pushes to `main` and pull-request updates. Each workflow first compares the relevant commits and decides whether its project is affected. Unaffected projects skip expensive checks and publish a successful final status.

| Changed files | API checks | Web checks |
| --- | --- | --- |
| Markdown only (including `docs/`) | Skip | Skip |
| `api/` non-Markdown files | Run | Skip |
| `web/` non-Markdown files | Skip | Run |
| Root `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml` | Skip | Run |
| `.github/workflows/ci_api.yml` | Run | Skip |
| `.github/workflows/ci_web.yml` | Skip | Run |
| Changes affecting both projects | Run | Run |

The API pipeline retains gofmt, go vet, Go tests and Valkey-backed integration tests. The Web pipeline retains check, test and build.

## Required checks

Use the final `API / ci` and `Web / ci` jobs as required checks in repository branch protection. The workflows are not filtered at the event level: this avoids required checks remaining Pending on documentation-only pull requests. The final jobs fail when change detection fails or when an affected project's CI fails.

Existing branch protection rules requiring the previous `ci` job names must be updated before enforcing the new names. Contribution policy remains independent.

## Change detection and limitations

Pull requests are compared against their merge base; pushes to `main` are compared against the event's previous commit. A missing or unavailable base causes checks to run conservatively. File deletions and renames are considered changed paths.

Markdown files within the API and Web trees are treated as documentation and do not trigger builds. If a Markdown file becomes a runtime input, update the matching workflow's detection rule. When a shared API contract source is introduced, add its path to both project workflows so contract changes validate both consumers.

## Verification scenarios

Check a Markdown-only pull request, API-only change, Web-only change, root dependency change, workflow edit, and combined API/Web change. Verify both final statuses and confirm that Valkey starts only when API checks are required.
