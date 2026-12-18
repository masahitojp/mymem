# mymem v0.1.0-alpha.9

## Temporary tables and concurrent queries

Fixed a hang when MySQL hit its internal TempTable memory limit during GROUP BY, DISTINCT or window queries. The rebuilt MySQL 8.4.13.1 guest preserves the exception handler that lets MySQL move temporary tables to disk and continue using the same connection (#39, #41).

The default `temptable_max_ram` is now 128 MiB, down from 1 GiB. This leaves more room within the guest's 512 MiB linear memory limit for other work, including new connection threads. It reduces the risk of errors 1041 and 1135 under concurrent aggregation. Large queries can spill earlier and take longer (#40, #42).

## Compatibility and installation

The public Go and Python APIs are unchanged. Regenerate snapshots with the updated guest and use matching host binaries for snapshot transfers.

```sh
python -m pip install mymem==0.1.0a9
go get github.com/masahitojp/mymem@v0.1.0-alpha.9
```

Python wheels target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64.
