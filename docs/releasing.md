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

## Verify a GitHub Release file

For releases built with the attestation workflow, verify a downloaded file
before installing or unpacking it. Use a recent [GitHub CLI](https://cli.github.com/manual/gh_attestation_verify)
authenticated to github.com. Set `file` to the local path and `expected_commit`
to the full commit ID from a trusted release review. In a trusted Git checkout,
`git rev-parse "refs/tags/$version^{commit}"` resolves the annotated release tag.
An ID taken only from the downloaded provenance JSON cannot establish trust.

```bash
gh attestation verify "${file:?set the path to the downloaded asset}" \
  --repo masahitojp/mymem \
  --source-ref refs/heads/main \
  --source-digest "${expected_commit:?set the full reviewed commit ID}" \
  --signer-workflow masahitojp/mymem/.github/workflows/release.yml
```

Require success for each file you use. The seven subjects are the four wheels,
the project-built GPL source archive, the provenance JSON and `SHA256SUMS`.
GitHub's automatic source links and Go proxy downloads are outside this check.
Alpha.13 predates these attestations. A missing attestation means the file
could not be verified using this method. Do not drop the source or signer
constraints to make verification pass.

This checks the bytes against a statement issued by the release workflow.
It relies on the workflow and its build jobs being trustworthy. It does not
establish reproducibility or audit the source. PyPI Trusted Publishing is
separate and pip does not run the command above.

## Release CI workflow (`.github/workflows/release.yml`)

- `operation=verify` (default): validates commit identity, version alignment, and
  release notes; runs native Go E2E, wheel build, and native installed-wheel Python
  E2E on all 4 platforms; builds the GPL source/provenance/`SHA256SUMS` bundle;
  publishes nothing.
- `operation=release` requires a manual dispatch on `main` at the exact
  `candidate_ref`. The workflow checks the dispatch SHA before checkout and
  checks the retrieved HEAD before building. If main moved before dispatch,
  review and qualify the new candidate.
- After qualification, a separate signing job checks the bundle against the
  qualified manifest, issues a public attestation for all seven files, and
  verifies each subject against the returned bundle. The publish job checks
  the same manifest before pushing the four tags and creating the release.
- A fresh job resolves the published root tag, downloads all seven assets,
  checks the manifest and independently discovers the attestations on GitHub.
  Success unlocks the four-platform public smoke checks and optional PyPI
  upload (`publish_pypi=true` with the `pypi` Trusted Publisher environment).
- `operation=publish-pypi` checks the candidate against the original tag and
  verifies the four downloaded wheels and `SHA256SUMS` against that commit's
  GitHub attestations. The dispatch commit may be newer. Only the verified
  wheels go to PyPI. A missing or invalid attestation stops the retry.
  The only checksum-only exceptions are `v0.1.0-alpha.1` through
  `v0.1.0-alpha.13`, which predate signing. Retries never issue attestations.

Run `python3 .github/tests/test_release.py -v` for the offline workflow checks.
They use Ruby's YAML parser, Bash, jq and sha256sum. A stub replaces the GitHub
CLI, so these tests exercise policy and failure handling without signing or
publishing files.

### Failure recovery

An attestation can be public even if tagging fails. Confirm the tag and release
state before retrying. If no tags exist, resolve the failure and requalify.
If tags or a release already exist, preserve them and investigate any partial
publication. A failed public verification leaves the GitHub Release and tags
in place. For a transient discovery outage, rerun the failed verification job
and its dependents in the same run. For a digest or identity mismatch, stop
distribution and investigate before any PyPI upload. Never move published
Go tags or use a PyPI retry to bypass a failed check.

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

## Updating the installation examples

During RC and final release preparation, draft the [Quickstart](quickstart.md)
update separately from the release commit. Use the approved Go tag and its
Python distribution version. Include the wheel link and the first release
providing server identity and lifecycle events in the draft. Review the
README before building wheels because PyPI displays the packaged copy.
Keep the published install commands usable while CI runs.

After publication, resolve all four Go modules without workspace replacements
and install the matching PyPI wheel in a fresh environment. Run both examples
outside the checkout and check for IDs 1,2 and 1,3. If either distribution is
missing or fails, keep the previous pair and record the failure.

Once both pass, merge the documentation update with the tested platforms
and versions. Check the [API table](compatibility.md#public-api-by-task) and
run the [tracing example](opentelemetry.md) against the published module
before documenting the consumer setup without local replacements.
