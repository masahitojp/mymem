#!/usr/bin/env python3
"""Compile sql_gis (Boost.Geometry) with -Oz on WASIX32 to keep binary/Go footprint compact."""
from pathlib import Path

path = Path("sql/CMakeLists.txt")
text = path.read_text()
marker = "TARGET_COMPILE_OPTIONS(sql_gis PRIVATE -Oz)"
if marker in text:
    raise SystemExit(0)

needle = "SET_TARGET_PROPERTIES(sql_gis PROPERTIES LINK_INTERFACE_MULTIPLICITY 3)\n"
if text.count(needle) != 1:
    raise RuntimeError("unexpected sql_gis target block in sql/CMakeLists.txt")

replacement = (
    needle
    + "IF(MYSQL_EXPERIMENT_WASIX32)\n"
    + "  TARGET_COMPILE_OPTIONS(sql_gis PRIVATE -Oz)\n"
    + "ENDIF()\n"
)
path.write_text(text.replace(needle, replacement, 1))
