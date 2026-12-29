# Comparing application SQL with MySQL 8.4

Run [the paired test](../python/tests/mysql84_parity.py) when qualifying a
beta candidate or changing the guest, authentication, connection limits or
temporary table handling. Docker is optional and only used for the reference
server. The normal wheel tests run independently.

## Reproduce on macOS arm64

Start in the repository root with a local Docker daemon on a Unix socket,
CPython 3.11 with OpenSSL 3, and Go 1.26.11. Use a clean checkout and rebuild
the wheel for each revision. Before starting either server, the test checks
that the bundled Go host has a clean VCS stamp matching HEAD and that the
installed Python sources match the checkout. Missing stamps, local edits
and stale wheels fail this check. Keep the Go toolchain available for `go version -m`.

```sh
set -eu
export GOTOOLCHAIN=go1.26.11
unset MYMEM_HOST_BINARY
D=$(mktemp -d)
python3.11 -m venv "$D/env"
python3.11 scripts/build_wheel.py --platform darwin-arm64 --out-dir "$D/dist"
"$D/env/bin/python" -m pip install -r python/tests/requirements-connector.txt "$D"/dist/*.whl
docker pull mysql@sha256:40cbe63f35f4ebcf8261d4bf3eceabce8a7d0043fef38b36315206a0c91a60ea
for n in 1 2; do
  "$D/env/bin/python" -I python/tests/mysql84_parity.py
done
go test -count=1 -timeout=3m -run '^TestMySQL84(TempTableSpill|ConnectionLimit)$' .
```

Each invocation creates a fresh mymem database and a disposable container
with a random administrator password and a loopback-only port. It accepts
no external DSN. The test changes global variables and creates accounts
only on these instances. The parent uses Docker's recorded container ID to remove
the container and anonymous volumes even on a worker timeout. If cleanup
also fails, the original failure is retained with a cleanup note.
If the parent is forcibly killed, check the printed container name before
removing any leftover test instance.
The pulled image and temporary build directory remain available for reuse.

## What a pass means

Expect `PASS: 30 paired checks` twice. The same pure Python connector
runs ordered queries on physical TCP sessions. The test compares typed
rows (including NULL), error numbers and SQLSTATE against fixed expectations
and the other server. Messages, exact spill counts and timings can differ.
Setup failures, missing cases and timeouts fail the run.

The connector has connect/read/write timeouts of 5/10/5 seconds. A separate
parent bounds each connect or query to 15 seconds and each worker to
120 seconds. Docker provisioning and cleanup run outside the worker budget.
After a statement error the same session must answer `SELECT 1`. For a
rejected login an existing observer must respond. After saturation only
1040 permits a reconnect retry, up to ten retries spaced 50 ms apart.

## Results on 2026-12-29

Both runs passed against mymem built from
`408d4ddec8018757c3424dedcfce7c6faad8ae40133004c2d08f7fadc91d9ef5`
(macOS arm64) and the Linux arm64 image selected by the index digest above
(official mysql:8.4.13, image version 8.4.13.1). Both servers reported
`8.4.13`. Connector/Python was 26.10.0. Both used TLS, autocommit,
REPEATABLE READ, UTC, utf8mb4_0900_ai_ci, the explicit SQL mode in
`MODE`, InnoDB fixtures, two ordinary connection slots, TempTable with
mmap disabled and a 2 MiB RAM limit for the spill cases.

| Check | Result on both servers |
| --- | --- |
| Commit, pending insert, rollback | A new reader saw the committed row with NULL. Only the writer saw the pending insert. Rollback restored the seed. |
| Duplicate key | 1062 / 23000, original row unchanged |
| ALTER TABLE, repeated ADD COLUMN | Existing row received default 7. Duplicate column returned 1060 / 42S21. |
| GROUP BY, DISTINCT, LAG over 20,000 rows | 20000, 20000, 35700. Each query increased the session's Created_tmp_disk_tables counter. |
| Wrong password, then valid login | 1045 / 28000, then ordered rows (0, 0) and (1, 1) |
| SELECT-only reader attempts DELETE | 1142 / 42000 |
| Ordinary login at limit | 1040 / 08004 |
| Reserved administrator, then another root | First succeeded. Second returned 1040 with no SQLSTATE exposed by this connector. |
| Recovery | Every health probe passed. Fresh reader connected with zero retries. |

Two disposable copies exercised the failure paths. Changing the duplicate
key expectation to SQLSTATE 99999 failed even though the servers agreed.
A 25-second pause inside the reference query triggered the query watchdog.
Neither container remained after failure.

These checks cover a single client configuration. Keep Go in-memory transport,
Live and Connector/Python C extension tests as independent regressions.
For a discrepancy, retain both outputs, effective settings, revision, image
digest and minimal SQL. Link an issue from [#71](https://github.com/masahitojp/mymem/issues/71)
before qualifying the candidate. Review any intentional exception under
[#66](https://github.com/masahitojp/mymem/issues/66) before changing an expectation.
