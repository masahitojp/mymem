from pathlib import Path

path = Path("sql/mysqld_daemon.cc")
source = path.read_text()
start = "int mysqld::runtime::mysqld_daemonize() {\n"
end = "}\n\n/**\n  Signal parent to exit."
assert source.count(start) == source.count(end) == 1
source = source.replace(start, start + """#ifdef __wasi__
  fprintf(stderr, "--daemonize is not supported on WASIX.\\n");
  return -2;
#else
""")
source = source.replace(end, "#endif\n" + end)
source = source.replace("#include <stdlib.h>\n", "#include <stdlib.h>\n#include <stdio.h>\n")
path.write_text(source)
