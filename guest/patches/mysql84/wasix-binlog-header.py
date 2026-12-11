"""Avoid including the unused process-clock header in WASIX binlog code."""
from pathlib import Path

path = Path("libs/mysql/binlog/event/binlog_event.h")
source = path.read_text()
before = "#else\n#include <sys/times.h>\n#endif"
if source.count(before) != 1:
    raise SystemExit("unexpected MySQL binlog header")
path.write_text(source.replace(
    before, "#elif !defined(__wasi__)\n#include <sys/times.h>\n#endif"
))
