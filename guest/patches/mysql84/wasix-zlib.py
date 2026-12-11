"""Give bundled zlib the unistd feature its WASIX configure already measured."""
from pathlib import Path

path = Path("extra/zlib/CMakeLists.txt")
source = path.read_text()
anchor = "ADD_SUBDIRECTORY(${ZLIB_VERSION_DIR})"
if source.count(anchor) != 1:
    raise SystemExit("unexpected MySQL zlib wrapper")
path.write_text(source.replace(anchor, '''IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX")
  ADD_COMPILE_DEFINITIONS(HAVE_UNISTD_H=1)
ENDIF()
''' + anchor))
