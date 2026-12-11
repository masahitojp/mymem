"""Use MySQL's existing no-resource-API behavior on WASIX."""
from pathlib import Path

for filename, before, after in [
    ("mysys/my_file.cc", "#ifndef _WIN32\n  rlimit existing;",
     "#if !defined(_WIN32) && !defined(__wasi__)\n  rlimit existing;"),
    ("mysys/my_init.cc", "#ifdef HAVE_GETRUSAGE\n    struct rusage rus;",
     "#if defined(HAVE_GETRUSAGE) && defined(HAVE_SYS_RESOURCE_H)\n"
     "    struct rusage rus;"),
]:
    path = Path(filename)
    source = path.read_text()
    if source.count(before) != 1:
        raise SystemExit(f"unexpected MySQL resource handling in {filename}")
    path.write_text(source.replace(before, after))

path = Path("configure.cmake")
source = path.read_text()
before = "CHECK_FUNCTION_EXISTS (getrusage HAVE_GETRUSAGE)"
if source.count(before) != 1:
    raise SystemExit("unexpected MySQL getrusage check")
path.write_text(source.replace(before, '''IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX" AND NOT HAVE_SYS_RESOURCE_H)
  UNSET(HAVE_GETRUSAGE CACHE)
  SET(HAVE_GETRUSAGE OFF)
ELSE()
  CHECK_FUNCTION_EXISTS (getrusage HAVE_GETRUSAGE)
ENDIF()'''))
