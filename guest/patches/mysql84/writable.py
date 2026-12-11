from pathlib import Path

path = Path("sql/sql_initialize.cc")
source = path.read_text()
needle = "    if (-1 != (fd = my_create(path, 0, flags, MYF(MY_WME)))) {"
assert source.count(needle) == 1
source = source.replace(needle, """#if defined(__wasi__)
    // Directory mode bits are not file access flags.
    fd = my_create(path, S_IRUSR | S_IWUSR, O_WRONLY | O_EXCL, MYF(MY_WME));
    if (fd != -1) {
#else
""" + needle + "\n#endif")
path.write_text(source)
