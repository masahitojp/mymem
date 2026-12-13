#!/usr/bin/env python3
"""Skip redundant static-binary DD restart work on WASIX32 clean restarts.

On WASIX32, mysqld is statically linked with fixed built-in charsets,
collations, and plugins (no dynamic plugin loading). During
--initialize-insecure (when building cold_baseline.tar.gz), all DD charset,
collation, INFORMATION_SCHEMA, and performance_schema metadata is populated
normally. On subsequent restarts (!opt_initialize), skipping the redundant
repopulate_charsets_and_collations write transaction, DD_UPDATE_I_S_METADATA,
and init_pfs_tables(DD_RESTART_OR_UPGRADE) cuts per-Start/Fork boot latency
while keeping INFORMATION_SCHEMA, collations, and character_sets intact.
"""
from pathlib import Path


def patch_bootstrapper() -> None:
    path = Path("sql/dd/impl/bootstrap/bootstrapper.cc")
    text = path.read_text()
    marker = "/* mymem: skip repopulate_charsets_and_collations on clean WASIX restart */"
    if marker in text:
        return

    old = """bool repopulate_charsets_and_collations(THD *thd) {
  /*"""
    new = f"""bool repopulate_charsets_and_collations(THD *thd) {{
#ifdef __wasi__
  {marker}
  if (!opt_initialize) {{
    bootstrap::DD_bootstrap_ctx::instance().set_stage(
        bootstrap::Stage::POPULATED);
    return false;
  }}
#endif
  /*"""
    if text.count(old) != 1:
        raise RuntimeError("unexpected repopulate_charsets_and_collations block in bootstrapper.cc")
    path.write_text(text.replace(old, new, 1))


def patch_mysqld() -> None:
    path = Path("sql/mysqld.cc")
    text = path.read_text()
    marker = "/* mymem: skip static-plugin I_S/PFS DD refresh on clean WASIX restart */"
    if marker in text:
        return

    old = """  if (!is_help_or_validate_option() && !opt_initialize &&
      dd::init(dd::enum_dd_init_type::DD_UPDATE_I_S_METADATA)) {
    LogErr(ERROR_LEVEL, ER_DD_UPDATING_PLUGIN_MD_FAILED);
    unireg_abort(MYSQLD_ABORT_EXIT);
  }

#ifdef WITH_PERFSCHEMA_STORAGE_ENGINE
  if (!is_help_or_validate_option()) {"""
    new = f"""#ifndef __wasi__
  {marker}
  if (!is_help_or_validate_option() && !opt_initialize &&
      dd::init(dd::enum_dd_init_type::DD_UPDATE_I_S_METADATA)) {{
    LogErr(ERROR_LEVEL, ER_DD_UPDATING_PLUGIN_MD_FAILED);
    unireg_abort(MYSQLD_ABORT_EXIT);
  }}
#endif

#ifdef WITH_PERFSCHEMA_STORAGE_ENGINE
  if (!is_help_or_validate_option()
#ifdef __wasi__
      && opt_initialize
#endif
  ) {{"""
    if text.count(old) != 1:
        raise RuntimeError("unexpected DD_UPDATE_I_S_METADATA / init_pfs_tables block in sql/mysqld.cc")
    path.write_text(text.replace(old, new, 1))


def main() -> None:
    patch_bootstrapper()
    patch_mysqld()


if __name__ == "__main__":
    main()
