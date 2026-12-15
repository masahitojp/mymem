# mymem v0.1.0-alpha.5

## Test SQL-created users with Connector/Python

Use `mymem.start(tls=True)` to let Connector/Python authenticate password-protected users created by your fixture SQL. A read-only account can now connect directly and exercise its grants after a fork or Live reset, without a separate login to warm the authentication cache.

```python
import mymem
import mysql.connector

with mymem.start(tls=True) as db:
    with mysql.connector.connect(**db.connection_info()) as conn, conn.cursor() as cur:
        cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
        print(cur.fetchone()[1])
```

See the [read-only user example](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.5/README.md#test-sql-created-users-with-mysqlconnector) for a complete SELECT and denied INSERT test.

## Compatibility

- TLS defaults to off. Enabling it adds a handshake to new encrypted connections. Leave `ssl_disabled` unset in Connector/Python.
- This option is for local tests with disposable credentials. Each server generates a fresh self-signed certificate. Plaintext clients can still connect. Connector/Python does not verify the server identity by default.
- Forks and Live replacements inherit the TLS setting. Use a matching host binary for transfers. The Go public API and existing startup-account behavior are unchanged.

## Installation

```sh
python -m pip install mymem==0.1.0a5
go get github.com/masahitojp/mymem@v0.1.0-alpha.5
```

Python wheels target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64. The release includes the GPL-2.0-only source archive, provenance and `SHA256SUMS`.
