# mymem v0.1.0-alpha.3

You can now keep your application's test username, password and database when switching to mymem. Set them once at startup and point the application at the returned host and port.

## Application accounts

- Go accepts `mymem.Options{User: "app", Password: "sample7", Database: "app_test"}`. Python accepts `mymem.start(user="app", password="sample7", database="app_test")`.
- The account receives privileges on the selected database. Omitting the database selects `test`. Omitting all three settings preserves the previous passwordless root connection.
- Snapshot forks, including transfers to another Python host, and Live resets inherit the account. Each new server completes an application login before it becomes available. Ready standbys need no additional login at checkout.
- Both the pure Python and C extension modes of MySQL Connector/Python are covered by wheel tests. The driver remains an optional test dependency.

## Startup and guest improvements

Clean restarts skip redundant MySQL data dictionary work. Frequently used guest memory accesses use optimized bounds checks. The embedded MySQL 8.4.13 build also trims unused OpenSSL algorithms to reduce the size of the generated Go module.

## Compatibility and limitations

Use disposable test credentials only. The local passwordless administrator remains available. Usernames and database names accept ASCII letters, digits, underscores and hyphens, up to 32 and 64 characters respectively. Passwords accept 1–128 printable ASCII characters.

After `FLUSH PRIVILEGES` or a password change, new Connector/Python connections can fail because the authentication cache has been cleared. Start a fresh instance or restore a snapshot with matching credentials. See the [build notes](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.3/docs/building.md#5-application-account-verification) for Linux OpenSSL compatibility with the Connector/Python C extension.

## Installation

```sh
go get github.com/masahitojp/mymem@v0.1.0-alpha.3
```

For Python, download the matching `0.1.0a3` wheel below and run `python -m pip install path/to/downloaded.whl`. Wheels target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64.

This alpha release includes the GPL-2.0-only source archive, provenance and `SHA256SUMS`.
