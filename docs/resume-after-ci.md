# Report one PR run back to its local Codex session

Run this local, one-shot watcher in a separate terminal. No Actions installation,
CI rerun or change to the PR is required. Use Python 3.11+, authenticated `gh`
with `gh event listen`, and an installed `codex` with `exec resume`. Keep the
original worktree and session available. The watcher reads `session_meta` for
**your explicit UUID** in `${CODEX_HOME:-~/.codex}/sessions`; there is no
`--last`, provider fallback or selection based on the PR branch.
Archived/cloud sessions are not supported.

## Choose the run before the PR is merged

Set `PR` to the number of your open PR and `SESSION_ID` to the UUID of the
local Codex session **you intend to resume**. From the checkout containing this
script, list `check.yml` runs associated with both that PR and its head
(both 40-char SHA-1 and 64-char SHA-256 commits are accepted):

```sh
REPO=masahitojp/mymem
SHA=$(gh pr view "$PR" -R "$REPO" --json state,headRefOid \
  --jq 'select(.state == "OPEN") | .headRefOid')
gh api -X GET "repos/$REPO/actions/workflows/check.yml/runs" \
  -f event=pull_request -f head_sha="${SHA:?No open PR head found}" --paginate \
  --jq ".workflow_runs[] | select(any(.pull_requests[]; .number == $PR)) | [.id, .status, .html_url] | @tsv"
```

Use the numeric PR number (not a URL). If `SHA` is empty, stop: the PR is not
open or the lookup failed. Set `RUN_ID` to the ID from the row you intend to
watch; do not substitute the latest run on the branch.

```sh
python3 scripts/resume_after_ci.py --pr "$PR" --run "$RUN_ID" \
  --sha "$SHA" --session "$SESSION_ID"
```

This previews the report **when CI completes**. To deliver it instead, add
`--execute` before starting the watcher. An eligible run that has already
completed is reported immediately. Otherwise the watcher listens to the PR
check-suite stream (`gh event listen`), rechecks the target after every attach
(including reconnect), and maps each suite through `actions/runs?check_suite_id=…`.
Each subscription window lasts at most two minutes. If no notification resolves
that run, the watcher rechecks **only the specified run** on timeout and opens a
new window if needed.

The run must match the repository, PR association, run ID and head SHA; runs
without that PR association are not eligible. Only `completed` is actionable.

Execution reserves `${XDG_STATE_HOME:-~/.local/state}/mymem/ci-resume/<run>-<attempt>`
before spawning Codex, ensuring at-most-once delivery across processes.
The watcher does not retry, repair, push or dispatch CI, and does not replace
Release CI handoff.
