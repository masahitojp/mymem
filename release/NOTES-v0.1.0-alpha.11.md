# mymem v0.1.0-alpha.11

## Recovery after concurrent query cancellations

Fixed a hang when many concurrent window queries spill internal temporary tables to disk. After clients cancelled their queries, InnoDB could run out of reusable buffer pool pages and stop making progress. This also affected monitoring queries that needed temporary tables (#46, #49).

The default InnoDB buffer pool grows from 12 MiB to 24 MiB. The TempTable RAM limit drops from 128 MiB to 112 MiB to leave room within the 512 MiB guest memory limit. Large aggregations may spill earlier. Queries can still take time to finish after clients disconnect.

## Compatibility and installation

The public Go and Python APIs and the MySQL 8.4.13.1 guest binary are unchanged.

```sh
python -m pip install mymem==0.1.0a11
go get github.com/masahitojp/mymem@v0.1.0-alpha.11
```
