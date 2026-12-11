# AGENTS.md

Start with [README.md](README.md), [docs/architecture.md](docs/architecture.md),
and [docs/building.md](docs/building.md).

- Keep the root Go module (`github.com/masahitojp/mymem`) free of generated guest
  source so root ZIP size stays small and Go proxy limits are respected.
- Pin every upstream source commit, tag, and archive SHA-256 in `guest/inputs.json`.
  Check Git source identity with `scripts/git_identity.py`.
- Keep verification proportional to the changed boundary: run `go test -race ./...`
  for pure Go core changes; rebuild/retranslate the MySQL 8.4 guest only when
  `guest/` or `scripts/` changes.
- Target scope is Go and Python with `Start`, `Snapshot`, `Fork`, and `Live`
  (no Django test-runner integration).
