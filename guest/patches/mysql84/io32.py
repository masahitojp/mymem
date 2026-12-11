from pathlib import Path

path = Path("storage/innobase/os/os0file.cc")
source = path.read_text()
needle = "  stat_info->block_size = statinfo->st_blksize;"
assert source.count(needle) == 1
path.write_text(source.replace(needle, needle + """
#ifdef __wasi__
  // The WASI stat ABI omits st_blksize. Buffered I/O on the owned Linux
  // datadir works with the observed 4 KiB preferred size.
  if (stat_info->block_size == 0) stat_info->block_size = 4096;
#endif"""))

path = Path("storage/innobase/include/os0atomic.h")
source = path.read_text()
needle = "#ifdef HAVE_IB_GCC_ATOMIC_THREAD_FENCE"
assert source.count(needle) == 1
path.write_text(source.replace(needle, "#if defined(HAVE_IB_GCC_ATOMIC_THREAD_FENCE) || defined(__wasm_atomics__)"))
