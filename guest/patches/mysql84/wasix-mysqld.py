from pathlib import Path

source = Path("sql/mysqld.cc")
code = source.read_text()

def replace(before, after):
    global code
    assert code.count(before) == 1, before
    code = code.replace(before, after)

replace(
    "  uid_t user_id = geteuid();\n",
    """#ifdef __wasi__
  // WASIX has no guest UID transitions and its libc reports UID zero.
  if (user != nullptr) {
    LogErr(ERROR_LEVEL, ER_FAIL_SETREUID, strerror(ENOSYS));
    unireg_abort(MYSQLD_ABORT_EXIT);
  }
  return PasswdValue{};
#else
  uid_t user_id = geteuid();
""",
)
replace(
    "  return PasswdValue{};\n}\n\nnamespace mysqld_funcs_unit_test",
    "  return PasswdValue{};\n#endif\n}\n\nnamespace mysqld_funcs_unit_test",
)
replace(
    "  assert(user_info_arg.IsVoid() == false);\n  if (setregid",
    """#ifdef __wasi__
  (void)user_info_arg;
  LogErr(ERROR_LEVEL, ER_FAIL_SETREUID, strerror(ENOSYS));
  unireg_abort(MYSQLD_ABORT_EXIT);
#else
  assert(user_info_arg.IsVoid() == false);
  if (setregid""",
)
replace(
    "}\n\n/** Change root user if started with @c --chroot . */",
    "#endif\n}\n\n/** Change root user if started with @c --chroot . */",
)
replace(
    "  if (chroot(path) == -1) {",
    """#ifdef __wasi__
  (void)path;
  LogErr(ERROR_LEVEL, ER_FAIL_CHROOT, strerror(ENOSYS));
  unireg_abort(MYSQLD_ABORT_EXIT);
#else
  if (chroot(path) == -1) {""",
)
replace(
    '  my_setwd("/", MYF(0));\n}\n#endif  // !_WIN32',
    '  my_setwd("/", MYF(0));\n#endif\n}\n#endif  // !_WIN32',
)
replace(
    "      struct rlimit rl;\n      rl.rlim_cur = rl.rlim_max = RLIM_INFINITY;\n      if (setrlimit(RLIMIT_CORE, &rl)) LogErr(WARNING_LEVEL, ER_CORE_VALUES);",
    """#ifdef __wasi__
      LogErr(WARNING_LEVEL, ER_CORE_VALUES);
#else
      struct rlimit rl;
      rl.rlim_cur = rl.rlim_max = RLIM_INFINITY;
      if (setrlimit(RLIMIT_CORE, &rl)) LogErr(WARNING_LEVEL, ER_CORE_VALUES);
#endif""",
)
replace(
    "#else\n    strmake(system_time_zone_dst_off, tzname[0],",
    """#elif defined(__wasi__)
    const time_t now = time(nullptr);
    struct tm local {};
    if (localtime_r(&now, &local) != nullptr) {
      strftime(system_time_zone_dst_off, sizeof(system_time_zone_dst_off),
               "%Z", &local);
      strmake(system_time_zone_dst_on, system_time_zone_dst_off,
              sizeof(system_time_zone_dst_on) - 1);
    }
#else
    strmake(system_time_zone_dst_off, tzname[0],""",
)
source.write_text(code)
