#ifndef MYSQL_EXPERIMENT_WASIX_FILE_LOCK_H
#define MYSQL_EXPERIMENT_WASIX_FILE_LOCK_H

#include <cerrno>
#include "my_io.h"

extern "C" int mysql_wasix_host_flock(int, int, int)
    __attribute__((import_module("wasip1_posix_extension"),
                   import_name("fd_flock")));

// The experimental guest uses only whole-file locks in an owned datadir.
// These locks are tied to the open file and do not coordinate with native
// mysqld POSIX record locks.
inline int mysql_wasix_file_lock(int fd, int lock_type, bool wait) {
  int mode;
  switch (lock_type) {
    case F_UNLCK: mode = 0; break;
    case F_RDLCK: mode = 1; break;
    case F_WRLCK: mode = 2; break;
    default: errno = EINVAL; return -1;
  }
  const int result = mysql_wasix_host_flock(fd, mode, wait);
  if (result == 0) return 0;
  errno = -result;  // The pinned WASIX libc uses WASI errno values.
  return -1;
}

#endif
