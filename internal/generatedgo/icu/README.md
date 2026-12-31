# MySQL ICU resources

These 42 little-endian ICU 77.1 files come from
[MySQL 8.4.13.1 extra/icu/icudt77l](https://github.com/mysql/mysql-server/tree/14f6f5119f993f74a8514352108d9337182d5be5/extra/icu/icudt77l).
The bytes match the Git blobs in the MySQL commit pinned in `guest/inputs.json`.
`LICENSE.txt` contains the ICU4C section of that commit's LICENSE, including
word break dictionary notices. The root THIRD_PARTY_LICENSES carries the
same notices for the Python wheels.

On a MySQL upgrade, check the ICU version and installation rules in
`extra/icu/CMakeLists.txt`. Replace the whole tree from the verified source
checkout, review the corresponding notices in both places and update the
source link above. For a new directory name update the embed path, manifest
validation and packaging test. Regenerate the manifest here on Linux with

```sh
find icudt77l -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum > SHA256SUMS
```

Run the packaging tests and the ICU regression tests in docs/building.md.
