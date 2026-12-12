#!/usr/bin/env python3
"""Avoid ~120 ms my_timer_init() busy-spin calibration loop on every WASIX32 mysqld startup."""
from pathlib import Path

path = Path("mysys/my_rdtsc.cc")
text = path.read_text()
marker = "/* mymem WASIX32 fast timer init */"
if marker in text:
    raise SystemExit(0)

needle = "void my_timer_init(MY_TIMER_INFO *mti) {\n"
if text.count(needle) != 1:
    raise RuntimeError("unexpected my_timer_init signature in mysys/my_rdtsc.cc")

replacement = (
    needle
    + "#ifdef __wasi__\n"
    + f"  {marker}\n"
    + "  mti->cycles.routine = 0;\n"
    + "  mti->cycles.frequency = 0;\n"
    + "  mti->cycles.resolution = 0;\n"
    + "  mti->cycles.overhead = 0;\n"
    + "  mti->nanoseconds.routine = MY_TIMER_ROUTINE_CLOCK_GETTIME;\n"
    + "  mti->nanoseconds.frequency = 1000000000;\n"
    + "  mti->nanoseconds.resolution = 1;\n"
    + "  mti->nanoseconds.overhead = 0;\n"
    + "  mti->microseconds.routine = MY_TIMER_ROUTINE_GETTIMEOFDAY;\n"
    + "  mti->microseconds.frequency = 1000000;\n"
    + "  mti->microseconds.resolution = 1;\n"
    + "  mti->microseconds.overhead = 0;\n"
    + "  mti->milliseconds.routine = MY_TIMER_ROUTINE_GETTIMEOFDAY;\n"
    + "  mti->milliseconds.frequency = 1000;\n"
    + "  mti->milliseconds.resolution = 1;\n"
    + "  mti->milliseconds.overhead = 0;\n"
    + "  mti->ticks.routine = 0;\n"
    + "  mti->ticks.frequency = 0;\n"
    + "  mti->ticks.resolution = 0;\n"
    + "  mti->ticks.overhead = 0;\n"
    + "  return;\n"
    + "#endif\n"
)
path.write_text(text.replace(needle, replacement, 1))
