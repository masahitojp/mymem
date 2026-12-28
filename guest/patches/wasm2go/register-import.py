from pathlib import Path
import sys

source = Path(sys.argv[1]) / "internal/codegen/wasip1_posix_module.go"
text = source.read_text()
anchor = '\t"fd_flock":                   true,'
if text.count(anchor) != 1:
    raise ValueError("the pinned POSIX import table has changed")
source.write_text(text.replace(anchor, anchor + '\n\t"mysql_fd_lock_process":      true,\n\t"mysql_command_gate": true,'))
