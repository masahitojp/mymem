from pathlib import Path
path = Path("sql/mysqld.cc")
source = path.read_text()
needle = "  //  Start signal handler thread.\n  start_signal_handler();"
assert source.count(needle) == 1
path.write_text(source.replace(needle, """  // Start signal handler for the listening server.
#ifdef __wasi__
  // The standalone initializer exits synchronously. Avoid waiting on a
  // Wasmer sigwaitinfo thread after the bootstrap has finished.
  if (!opt_initialize) start_signal_handler();
#else
  start_signal_handler();
#endif"""))
