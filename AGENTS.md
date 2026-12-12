# AGENTS.md

Start with [README.md](README.md), [docs/architecture.md](docs/architecture.md),
and [docs/building.md](docs/building.md).

## Development cycle

`Explore → Challenge → Human decision → Implement → Verify`

Do not mix architectural exploration and full implementation in one task unless
explicitly requested. Use small bounded spikes to reduce uncertainty before
expensive changes. Keep open work tracked in GitHub Issues.

Repository-local skills live in `.agents/skills/`:
- `create-issue`: draft a decision-driven GitHub issue with verified evidence and explicit uncertainties.
- `polish-issue`: resolve pre-implementation technical uncertainties on an issue (`READY`, `NEEDS_RESEARCH`, `NEEDS_DECISION`, `SPLIT`, or `NO_GO`) without starting unapproved coding.
- `review`: conduct a SHA-pinned milestone technical review at an integration, qualification, or adoption gate.
- `release`: prepare and submit a versioned release (`vX.Y.Z-alpha.N` or `vX.Y.Z`) to Release CI; never choose the version.

## Repository invariants & boundaries

- Target scope is Go and Python with `Start`, `Snapshot`, `Fork`, and `Live`
  (no Django test-runner integration).
- Keep the root Go module (`github.com/masahitojp/mymem`) separate from
  `internal/generatedgo` (`internal/generatedgo/go.mod`) so Go proxy limits
  (< 500 MiB uncompressed) and build caching across wrapper-only releases are respected.
- Pin every upstream source commit, tag, and archive SHA-256 in `guest/inputs.json`.
  Check Git source identity with `scripts/git_identity.py`.
- Keep verification proportional to the changed boundary: run `go test -race`
  on `./internal/...` and `./internal/generatedgo/code/base` for core changes
  (never run `-race` on `internal/generatedgo/code/p*`);
  run full Go/Python E2E when runtime or host wiring changes;
  rebuild/retranslate the MySQL 8.4 guest only when `guest/` or `scripts/` changes.
- For Human Review, open with one decision needed now, a short recommendation and
  its decisive reason, plus the strongest material objection when one exists.
- Never poll CI from inside the agent loop; submit/hand off and stop. For open PR
  `check.yml` runs, use the local event-driven one-shot watcher
  `scripts/resume_after_ci.py` (see `docs/resume-after-ci.md`).
