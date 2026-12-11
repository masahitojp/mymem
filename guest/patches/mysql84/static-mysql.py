from pathlib import Path

path = Path("extra/icu/CMakeLists.txt")
text = path.read_text()
needle = 'IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX")\n  SET_PROPERTY'
assert text.count(needle) == 1
path.write_text(text.replace(needle, """IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX")
  IF(CMAKE_SYSTEM_PROCESSOR STREQUAL "wasm32")
    TARGET_COMPILE_DEFINITIONS(icuuc PUBLIC U_ENABLE_DYLOAD=0)
  ENDIF()
  SET_PROPERTY"""))
