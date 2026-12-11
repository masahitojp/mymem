from pathlib import Path

path = Path("storage/innobase/os/os0event.cc")
source = path.read_text()
needle = "#include <time.h>\n"
assert source.count(needle) == 1
path.write_text(source.replace(needle, needle + """
#ifdef HAVE_SYS_TIME_H
#include <sys/time.h>
#endif
"""))
