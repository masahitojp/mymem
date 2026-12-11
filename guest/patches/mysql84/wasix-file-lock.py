"""Wire the tested WASIX whole-file lock host import into MySQL."""
from pathlib import Path
import sys

def replace(name, old, new):
    file = Path(name)
    text = file.read_text()
    if text.count(old) != 1:
        raise SystemExit(f"unexpected MySQL lock code in {name}")
    file.write_text(text.replace(old, new))

replace("include/my_io.h", '#include <mysql/components/services/bits/my_io_bits.h>',
    '#include <mysql/components/services/bits/my_io_bits.h>\n\n'
    '#if defined(__wasi__) && !defined(F_RDLCK)\n'
    '// Internal lock tags for the experimental WASIX backends.\n'
    '#define F_RDLCK 0\n#define F_WRLCK 1\n#define F_UNLCK 2\n#endif')
replace("storage/myisam/my_lock.cc", '#include "storage/myisam/myisam_sys.h"',
    '#include "storage/myisam/myisam_sys.h"\n'
    '#ifdef __wasi__\n#include "wasix_file_lock.h"\n#endif')
replace("storage/myisam/my_lock.cc",
    "  if (my_disable_locking) return 0;\n\n#if defined(_WIN32)",
    "  if (my_disable_locking) return 0;\n\n"
    "#if defined(__wasi__)\n"
    "  if (mysql_wasix_file_lock(fd, locktype, !(MyFlags & MY_DONT_WAIT)) == 0)\n"
    "    return 0;\n"
    "#elif defined(_WIN32)")
replace("storage/innobase/os/os0file.cc", "#ifdef USE_FILE_LOCK\n/** Obtain",
    '#ifdef USE_FILE_LOCK\n#ifdef __wasi__\n#include "wasix_file_lock.h"\n#endif\n/** Obtain')
replace("storage/innobase/os/os0file.cc", "  struct flock lk;\n\n  lk.l_type = F_WRLCK;",
    "  #ifdef __wasi__\n"
    "  const int lock_result = mysql_wasix_file_lock(fd, F_WRLCK, false);\n"
    "  #else\n"
    "  struct flock lk;\n\n  lk.l_type = F_WRLCK;")
replace("storage/innobase/os/os0file.cc", "  if (fcntl(fd, F_SETLK, &lk) == -1) {",
    "  const int lock_result = fcntl(fd, F_SETLK, &lk);\n"
    "  #endif\n"
    "  if (lock_result == -1) {")
Path("include/wasix_file_lock.h").write_text(Path(sys.argv[1]).read_text())
