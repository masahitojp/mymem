"""Apply the narrow MySQL WASIX timer experiment to a disposable checkout."""
from pathlib import Path
import sys

def replace(name, before, after):
    path = Path(name)
    contents = path.read_text()
    if contents.count(before) != 1:
        raise SystemExit(f"unexpected MySQL source in {name}")
    path.write_text(contents.replace(before, after))

replace(
    "configure.cmake",
    'IF(NOT HAVE_POSIX_TIMERS AND NOT HAVE_KQUEUE_TIMERS AND NOT WIN32)\n'
    '  MESSAGE(FATAL_ERROR "No mysys timer support detected!")\nENDIF()',
    'OPTION(WITH_WASIX_TIMERS "Use the experimental WASIX mysys timer" OFF)\n'
    'IF(WITH_WASIX_TIMERS)\n'
    '  IF(NOT CMAKE_SYSTEM_NAME STREQUAL "WASIX")\n'
    '    MESSAGE(FATAL_ERROR "WITH_WASIX_TIMERS requires a WASIX toolchain")\n'
    '  ENDIF()\n'
    '  SET(HAVE_WASIX_TIMERS 1)\n'
    'ELSEIF(NOT HAVE_POSIX_TIMERS AND NOT HAVE_KQUEUE_TIMERS AND NOT WIN32)\n'
    '  MESSAGE(FATAL_ERROR "No mysys timer support detected!")\nENDIF()',
)
replace("config.h.cmake", "#cmakedefine HAVE_POSIX_TIMERS 1",
        "#cmakedefine HAVE_POSIX_TIMERS 1\n#cmakedefine HAVE_WASIX_TIMERS 1")
replace("include/my_timer.h", "#ifdef HAVE_POSIX_TIMERS",
        "#ifdef HAVE_WASIX_TIMERS\n"
        "struct Wasix_timer_state;\n"
        "using os_timer_t = Wasix_timer_state *;\n"
        "#elif defined(HAVE_POSIX_TIMERS)")
replace(
    "mysys/CMakeLists.txt",
    "IF(HAVE_POSIX_TIMERS)\n"
    "  LIST(APPEND MYSYS_SOURCES posix_timers.cc)\n"
    "ENDIF()\n\n"
    "IF(HAVE_KQUEUE_TIMERS)\n"
    "  LIST(APPEND MYSYS_SOURCES kqueue_timers.cc)\n"
    "ENDIF()",
    "IF(HAVE_WASIX_TIMERS)\n"
    "  LIST(APPEND MYSYS_SOURCES wasix_timers.cc)\n"
    "ELSEIF(HAVE_POSIX_TIMERS)\n"
    "  LIST(APPEND MYSYS_SOURCES posix_timers.cc)\n"
    "ELSEIF(HAVE_KQUEUE_TIMERS)\n"
    "  LIST(APPEND MYSYS_SOURCES kqueue_timers.cc)\n"
    "ENDIF()",
)
Path("mysys/wasix_timers.cc").write_text(Path(sys.argv[1]).read_text())
