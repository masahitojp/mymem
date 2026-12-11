"""Use ICU's existing timezone fallback for WASIX libc."""
from pathlib import Path

path = Path("extra/icu/CMakeLists.txt")
source = path.read_text()
path.write_text(source + """
IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX")
  SET_PROPERTY(SOURCE ${ICU_VERSION_DIR}/source/common/putil.cpp APPEND
    PROPERTY COMPILE_DEFINITIONS U_HAVE_TIMEZONE=0 U_HAVE_TZNAME=0)
ENDIF()
""")

path = Path("extra/icu/icu-release-77-1/source/i18n/double-conversion-utils.h")
source = path.read_text()
old = "defined(__EMSCRIPTEN__) || defined(__wasm32__)"
if source.count(old) != 1:
    raise SystemExit("unexpected ICU double-conversion platform list")
path.write_text(source.replace(old, old + " || defined(__wasm64__)"))
