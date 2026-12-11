"""Allow the bundled target protobuf library to use a matching native protoc."""
from pathlib import Path

path = Path("cmake/protobuf.cmake")
source = path.read_text()
before = '  SET(PROTOBUF_PROTOC_EXECUTABLE protoc CACHE INTERNAL "")'
if source.count(before) != 1:
    raise SystemExit("unexpected MySQL bundled protobuf configuration")
path.write_text(source.replace(before, '''  IF(CMAKE_CROSSCOMPILING AND MYSQL_WASIX_HOST_PROTOC)
    SET(PROTOBUF_PROTOC_EXECUTABLE "${MYSQL_WASIX_HOST_PROTOC}" CACHE INTERNAL "")
  ELSE()
    SET(PROTOBUF_PROTOC_EXECUTABLE protoc CACHE INTERNAL "")
  ENDIF()'''))

# MySQL's X subdirectory otherwise always configures a target protoc plugin,
# even when the X listener and Router are both explicitly disabled.
path = Path("plugin/x/CMakeLists.txt")
source = path.read_text()
before = 'OPTION(WITH_MYSQLX "Build MySQL X plugin" ON)'
if source.count(before) != 1:
    raise SystemExit("unexpected MySQL X options")
path.write_text(source.replace(before, before + '''
IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX" AND NOT WITH_MYSQLX AND NOT WITH_ROUTER)
  RETURN()
ENDIF()'''))
