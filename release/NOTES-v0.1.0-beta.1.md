# mymem v0.1.0-beta.1

This first beta introduces the [Go and Python compatibility policy](https://github.com/masahitojp/mymem/blob/v0.1.0-beta.1/docs/compatibility.md) for integration tests using MySQL 8.4.13.1. If you are upgrading from alpha, review these changes before running your suite.

## Snapshot ownership

- Default snapshots still consume the source and require disconnected clients.
- With Go `Rollback: true` or Python `rollback=True`, capture can disconnect clients and discard uncommitted ordinary InnoDB writes. Remove the flag if a connected client should block capture. Resolve prepared XA transactions first (#73).
- With `KeepDatabase: true` or `keep_database=True`, capture leaves the source and its sessions open. Close the source separately. Finish transactions, release WRITE locks and stop scheduled work before capture. Forks start without temporary tables and with empty MEMORY tables. The two flags are mutually exclusive (#74).

## Changes that can affect existing tests

- The previously ignored command timeout now defaults to 30 seconds per external command, including lock waits and result delivery. Expiry invalidates the entire instance and all its sessions. Start or fork a replacement. For longer queries use `mymem.Options{QueryTimeout: 2 * time.Minute}` or `mymem.start(query_timeout=120)`. Upgrade custom Python hosts together with the package (#75).
- Remove the MariaDB-only `innodb_snapshot_isolation` startup option, even if set to OFF. It now returns `invalid_options` (#69).
- The guest now checks for allocation failure when writing initial InnoDB file pages (#64). The 512 MiB guest ceiling remains. Limit active queries when using large sorts or temporary tables. Sustained memory exhaustion can still invalidate an instance.

## Install and verify

```sh
go get github.com/masahitojp/mymem@v0.1.0-beta.1
python -m pip install mymem==0.1.0b1
```

For GitHub downloads, follow the [verification guide](https://github.com/masahitojp/mymem/blob/v0.1.0-beta.1/docs/releasing.md#verify-a-github-release-file) to check the four wheels, project source archive, provenance JSON and SHA256SUMS against the release workflow and reviewed commit (#65).
