# mymem v0.1.0-beta.2

This beta keeps MySQL 8.4.13.1 and the Go and Python APIs from beta.1.

## Unicode regular expressions

The embedded server now includes the ICU data used by MySQL for Unicode regular expressions. Instances share the initial data through copy-on-write views. If your tests previously expected a failure from missing ICU data, check the returned matches after upgrading (#94).

## Runtime and diagnostics

- The MySQL guest was regenerated with an updated wasm2go converter that checks memory32 accesses against the guest's logical memory bounds (#91).
- The [temporary table diagnostics](https://github.com/masahitojp/mymem/blob/v0.1.0-beta.2/README.md#diagnose-temporary-table-spills) explain how to measure spills using session counters on a single connection. Performance Schema remains disabled (#89).
- Additional tests and model checks cover which committed rows are captured by KeepDatabase snapshots (#87, #88).

## Upgrade

- Go — `go get github.com/masahitojp/mymem@v0.1.0-beta.2`
- Python — `python -m pip install mymem==0.1.0b2`
