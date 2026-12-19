# mymem v0.1.0-alpha.12

## Faster recovery after query cancellations

When many clients cancel concurrent window queries, MySQL can keep processing outstanding work after the clients disconnect. This release reduces contention in the translated runtime by using a per-instance atomic counter for memory fences. Fences still wait for protected memory operations to finish (#51, #53).

In two local macOS arm64 comparisons with 32 workers, the database returned to idle about 19 seconds after the workers exited, down from 42–46 seconds in alpha.11. These measurements cover recovery after load stops. New connections can still fail while the server is saturated. See [PR #53](https://github.com/masahitojp/mymem/pull/53) for the workload and results.

## Compatibility and installation

The Go and Python APIs, memory limits and MySQL 8.4.13.1 guest binary are unchanged. CI and release workflows now use Node.js 24 actions (#54).

```sh
python -m pip install mymem==0.1.0a12
go get github.com/masahitojp/mymem@v0.1.0-alpha.12
```
