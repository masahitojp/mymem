# mymem v0.1.0-alpha.13

## Test connection limits with fewer clients

Set the session limit at startup with `ServerOptions: map[string]string{"max_connections": "4"}` in Go or `mymem.start(server_options={"max_connections": "4"})` in Python. Use a decimal string from 1 through 151 without signs, spaces or leading zeros. The default remains 151. Snapshots, forks and Live resets preserve the setting. Changing the SQL variable alone leaves the host limit unchanged (#57).

At the limit, ordinary logins now receive MySQL error 1040. One extra session is reserved for an administrator with `CONNECTION_ADMIN`. Under sustained overload, a handshake that cannot reach MySQL may still encounter a TCP disconnect or Go's `ErrCapacity` (#55).

## Memory pressure and shared runners

The rebuilt MySQL 8.4.13.1 guest handles two allocation failures that could terminate the instance (#60). A failed global status table allocation can return SQL 1041. During sorting, MySQL can flush a chunk and retry the row, or return SQL 1038 if it still lacks memory.

The 512 MiB guest memory ceiling is unchanged. Other allocation failures can still make an instance unusable, even within the supported connection range. Limit concurrent queries for memory-intensive tests. See [Sharing CPU on CI](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.13/docs/shared-ci.md) for Go and Python examples (#58).

## Installation

```sh
python -m pip install mymem==0.1.0a13
go get github.com/masahitojp/mymem@v0.1.0-alpha.13
```
