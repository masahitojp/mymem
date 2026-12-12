---
name: release
description: Prepare and submit a mymem release when the human explicitly requests a versioned release; never choose the version.
---

# Release mymem

Read `AGENTS.md` and `docs/releasing.md` from the repository root. They own
release policy; this skill only prepares and submits to Release CI.

Require an explicit human version, e.g. `release v0.1.0-alpha.1` or `release v0.1.0`.
If no version was specified, stop and ask for it; never infer, choose, or recommend
a version. An explicit versioned release request authorizes preparation, commit,
push, and one `release.yml` dispatch as one transaction (no second publication
approval gate).

1. Run `python3 scripts/release_prepare.py preflight <version>`. Stop on any unmet
   prerequisite (dirty tree, non-`main` branch, non-fast-forward `origin/main`, or
   already-used tag). Never discard dirty changes or force-push.
2. Run `python3 scripts/release_prepare.py bump <version>` to update the semantic
   version in `python/mymem/_version.py` and internal submodule `require` versions
   in `go.mod`, `internal/control/go.mod`, and `internal/generatedgo/go.mod`.
3. Write `release/NOTES-<version>.md` with a heading containing `<version>` that
   accurately summarizes user-visible features, fixes, and compatibility notes.
4. Run `python3 scripts/release_prepare.py submit <version> --operation release`
   (or `--operation verify` if the human explicitly asked for a publication-free
   audit, and add `--publish-pypi` only when explicitly requested).
5. Report the returned version, candidate SHA, operation, and workflow URL.
   Do not busy-poll CI in a sleep loop; watch the dispatched run asynchronously
   via a non-blocking background watcher (`gh run watch <run-id> --exit-status`)
   and report the final result once notified.

Return:

```text
Release submitted.
Version: <version>
Candidate: <sha>
Operation: <verify|release>
Workflow: <url>

CI now owns qualification, publication, and public smoke.
```
