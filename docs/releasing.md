# Releasing mymem

## Release contract

Every `mymem` release publishes from a single verified Git source commit on `main`:

- **Go modules (4 coordinated tags on the exact candidate commit):**
  - `internal/vX.Y.Z[-stage.N]`
  - `internal/generatedgo/vX.Y.Z[-stage.N]`
  - `internal/control/vX.Y.Z[-stage.N]`
  - `vX.Y.Z[-stage.N]` (root `github.com/masahitojp/mymem`)
- **Python host-only platform wheels (`CGO_ENABLED=0`, < 100 MiB each):**
  - `linux-x86_64` (`manylinux_2_28_x86_64.musllinux_1_2_x86_64`)
  - `linux-aarch64` (`manylinux_2_28_aarch64.musllinux_1_2_aarch64`)
  - `darwin-arm64` (`macosx_15_0_arm64`)
  - `windows-x86_64` (`win_amd64`)
- **GPL-2.0-only compliance & provenance bundle:**
  - `mymem-<version>-source.tar.gz`
  - `mymem-<version>-provenance.json`
  - `SHA256SUMS`

## Release CI workflow (`.github/workflows/release.yml`)

- `operation=verify` (default): validates commit identity, version alignment, and
  release notes; runs native Go E2E, wheel build, and native installed-wheel Python
  E2E on all 4 platforms; builds the GPL source/provenance/`SHA256SUMS` bundle;
  publishes nothing.
- `operation=release`: runs the same 4-platform qualification and guards, then
  creates & pushes the 4 Go tags, creates the GitHub Release, optionally uploads
  wheels to PyPI (when `publish_pypi=true` and the `pypi` OIDC Trusted Publisher
  environment is configured), and runs post-publication public smoke checks via
  `proxy.golang.org` and the GitHub Release wheels on all 4 platforms.

## Preparing and submitting a release

Use the repository-local `release` skill (`.agents/skills/release/SKILL.md`) or run:

```bash
python3 scripts/release_prepare.py preflight v0.1.0-alpha.1
python3 scripts/release_prepare.py bump v0.1.0-alpha.1
# Write release/NOTES-v0.1.0-alpha.1.md (must mention v0.1.0-alpha.1)
python3 scripts/release_prepare.py submit v0.1.0-alpha.1 --operation release
```

For a publication-free CI audit before releasing, pass `--operation verify`.
To also upload wheels to PyPI after configuring Trusted Publishing (`pypi` environment
on GitHub Actions), pass `--publish-pypi`.

After submission, CI owns build, qualification, publication, and public smoke.
Do not busy-poll CI in a sleep loop; use a non-blocking background watcher
(`gh run watch <run-id> --exit-status` with reactive wakeup) to wait and report
completion when notified.
