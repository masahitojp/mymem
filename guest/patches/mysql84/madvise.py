from pathlib import Path

path = Path("storage/innobase/buf/buf0buf.cc")
source = path.read_text()
needle = "#ifdef HAVE_MADV_DONTDUMP\n"
assert source.count(needle) == 2
path.write_text(source.replace(needle, "#if defined(HAVE_MADV_DONTDUMP) && defined(HAVE_MADVISE)\n"))
