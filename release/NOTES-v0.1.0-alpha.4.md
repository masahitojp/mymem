# mymem v0.1.0-alpha.4

Go and Python tests can now load CSV fixtures with `LOAD DATA LOCAL INFILE` using the application account. Enable it at startup to skip the separate root connection and `SET GLOBAL` step.

## Load local fixtures

- Python: `mymem.start(user="test", password="sample7", database="app_test", server_options={"local_infile": "ON"})`
- Go: set `ServerOptions: map[string]string{"local_infile": "ON"}` in `mymem.Options`.

The setting applies to one instance. Snapshot forks, including transfers to another matching Python host, and Live resets inherit it. The default remains OFF and application account privileges are unchanged.

The client must also allow local transfers. Use `allow_local_infile=True` on the Connector/Python seed connection or register just the fixture path with Go's `mysql.RegisterLocalFile` and deregister it after use. Only enable transfers for trusted test servers because a server can request files readable by the client. See the [fixture examples](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.4/README.md#load-local-test-fixtures).

## Installation

```sh
python -m pip install mymem==0.1.0a4
go get github.com/masahitojp/mymem@v0.1.0-alpha.4
```

Python wheels target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64. The GitHub release includes the GPL-2.0-only source archive, provenance and `SHA256SUMS`.
