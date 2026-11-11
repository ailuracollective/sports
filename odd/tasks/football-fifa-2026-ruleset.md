# Football 2026/27 ruleset

## Specs

- **S1** — From the request, "crea un nuevo reglamento para futbol, usa el
  vigente del 2026 por la fifa":
  > Crear un reglamento de fútbol con las Reglas de Juego 2026/27, incluyendo
  > las capacidades nuevas que introducen: sustituciones (5/8/11), cuenta atrás
  > de 5 s en saques, 10 s para salir al ser sustituido y opciones de VAR.
- **S2** — Decision taken with the requester: the deliverable is a built-in
  `fifa-2026` draft template seeded by `discipline.Bootstrap`, and the 2026/27
  changes are modelled as capabilities, not as free text or documentation only.
- **S3** — Constraints: follow `api/AGENTS.md`, Clean Architecture and existing
  platform conventions. Do not modify applied migrations or duplicate shared
  infrastructure. Capabilities stay code-owned; only administrators supply
  parameters.
- **S4** — Source of truth for the values: The IFAB, *Laws of the Game 2026/27*
  (effective 1 July 2026), circular 32 of 31 March 2026 and circular 33 of
  19 May 2026. Summary of the relevant changes:
  - Law 3 — senior 'A' international friendlies: 8 substitutes, or 11 if both
    teams agree and inform the referee; 3 substitution opportunities plus
    half-time.
  - Law 3 — the substituted player has 10 seconds to leave the field; if not,
    the substitute waits until the first stoppage after one minute.
  - Law 15/16 — a visible 5-second countdown when a throw-in or goal kick is
    delayed; over the limit the restart goes to the opposing team (corner kick
    for a goal kick).
  - VAR protocol — red cards from a clearly wrong second yellow card and
    mistaken identity become reviewable; corners are a competition option.
- **S5** — Non-goals: competition assignment, match execution, and publishing
  the seeded revision. The seed stays a draft, like the `default` templates.

## Tasks

- **T1** — Capability registry: add `match.substitutions`,
  `match.substitution_exit` (requires `match.substitutions`),
  `restart.countdown` and `officiating.var` to
  `internal/platform/capability/builtin/builtin.go`, all version 1.
- **T2** — Seeds: `internal/discipline/bootstrap.go` now declares rulesets per
  modality, keeps the `default` template ids so existing databases are
  untouched, and adds `fifa-2026` for `football-11`. Readable seed ids are
  `ruleset-football-11-fifa-2026` and `version-football-11-fifa-2026`.
- **T3** — Tests: `bootstrap_test.go` pins the new counts and asserts the
  seeded parameters and the idempotency of a second bootstrap.
- **T4** — Documentation: `api/README.md` describes the seeded templates and
  this log records the source and the decisions.

## Log

- **L1** — The request said "el vigente del 2026 por la fifa"; the current
  edition is the IFAB *Laws of the Game 2026/27*, which FIFA adopts. The
  ruleset name says 2026/27 and its description credits IFAB/FIFA.
- **L2** — Substitution limits are competition parameters, not a single law
  value. The capability keeps `max_used`, the two friendly limits from Law 3
  and `opportunities`, and the seeded ruleset uses 5 / 8 / 11 / 3.
- **L3** — The seed keeps the original `default` ids (`ruleset-football-11`,
  `version-football-11`) because existing databases already hold those rows and
  the lookup is by `(modality_id, code)`. Only the new ruleset uses the
  suffixed ids, so no applied data changes.
- **L4** — Verification: `gofmt`, `go vet ./...`,
  `revive -config revive.toml ./...` and `go test ./...` (861 tests) passed.
