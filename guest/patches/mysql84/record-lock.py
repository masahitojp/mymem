"""Bridge MySQL's InnoDB locks to real process-owned POSIX locks on Linux."""
from pathlib import Path
import sys

def replace(name, before, after, count=1):
    path = Path(name)
    source = path.read_text()
    assert source.count(before) == count, name
    path.write_text(source.replace(before, after))

if sys.argv[1] == "mysql":
    replace("include/wasix_file_lock.h", '// The experimental guest uses only whole-file locks',
            '''extern "C" int mysql_wasix_host_process_lock(int, int, int)
    __attribute__((import_module("wasip1_posix_extension"),
                   import_name("mysql_fd_lock_process")));

// The experimental guest uses only whole-file locks''')
    replace("storage/innobase/os/os0file.cc",
            "  const int lock_result = mysql_wasix_file_lock(fd, F_WRLCK, false);",
            """  const int status = mysql_wasix_host_process_lock(fd, 2, 0);
  if (status < 0) errno = -status;
  const int lock_result = status == 0 ? 0 : -1;""")
    sys.exit()

replace("lib/virtual-fs/src/host_fs.rs",
        "    fn metadata(&self) -> std::fs::Metadata {",
        """    #[cfg(target_os = "linux")]
    pub fn mysql_process_lock(&self, mode: i32, wait: bool) -> std::io::Result<()> {
        use std::os::fd::AsRawFd;
        if !self.inner_std.metadata()?.is_file() {
            return Err(std::io::Error::from(std::io::ErrorKind::Unsupported));
        }
        let kind = match mode {
            0 => libc::F_UNLCK,
            1 => libc::F_RDLCK,
            2 => libc::F_WRLCK,
            _ => return Err(std::io::Error::from(std::io::ErrorKind::InvalidInput)),
        };
        let mut lock: libc::flock = unsafe { std::mem::zeroed() };
        lock.l_type = kind as _;
        lock.l_whence = libc::SEEK_SET as _;
        let cmd = if wait { libc::F_SETLKW } else { libc::F_SETLK };
        if unsafe { libc::fcntl(self.inner_std.as_raw_fd(), cmd, &lock) } == -1 {
            return Err(std::io::Error::last_os_error());
        }
        Ok(())
    }

    fn metadata(&self) -> std::fs::Metadata {""")
path = Path("lib/wasix/src/lib.rs")
source = path.read_text()
for environment in ("env", "ctx"):
    before = f"        wasmer::Function::new_typed_with_env(store, {environment}, mysql_fd_flock));"
    assert source.count(before) == 1
    source = source.replace(before, before + f'''
    #[cfg(target_os = "linux")]
    imports.define("wasip1_posix_extension", "mysql_fd_lock_process",
        wasmer::Function::new_typed_with_env(store, {environment}, mysql_fd_lock_process));''')
path.write_text(source + '''
#[cfg(target_os = "linux")]
fn mysql_fd_lock_process(ctx: wasmer::FunctionEnvMut<'_, WasiEnv>, fd: i32, mode: i32, wait: i32) -> i32 {
    use crate::fs::Kind;
    use std::io::ErrorKind;
    if fd < 0 || !(0..=2).contains(&mode) || !(0..=1).contains(&wait) {
        return -(Errno::Inval as i32);
    }
    let descriptor = {
        let (_, state) = unsafe { ctx.data().get_memory_and_wasi_state(&ctx, 0) };
        match state.fs.get_fd(fd as u32) {
            Ok(entry) => entry,
            Err(e) => return -(e as i32),
        }
    };
    let handle = {
        let kind = descriptor.inode.read();
        let Kind::File { handle: Some(handle), .. } = &*kind else {
            return -(Errno::Notsup as i32);
        };
        handle.clone()
    };
    let file = handle.read().unwrap();
    let Some(host) = file.as_ref().upcast_any_ref().downcast_ref::<virtual_fs::host_fs::File>() else {
        return -(Errno::Notsup as i32);
    };
    match host.mysql_process_lock(mode, wait != 0) {
        Ok(()) => 0,
        Err(e) if matches!(e.kind(), ErrorKind::WouldBlock | ErrorKind::PermissionDenied) => -(Errno::Again as i32),
        Err(e) if e.kind() == ErrorKind::Interrupted => -(Errno::Intr as i32),
        Err(_) => -(Errno::Io as i32),
    }
}
''')

replace("lib/wasix/src/fs/mod.rs",
        "        let flush_target = Self::file_flush_target(&fd_ref.inode);",
        """        let flush_target = Self::file_flush_target(&fd_ref.inode);
        #[cfg(target_os = "linux")]
        if let Some(handle) = &flush_target {
            let file = handle.read().unwrap();
            if let Some(host) = file.as_ref().upcast_any_ref().downcast_ref::<virtual_fs::host_fs::File>() {
                // Traditional POSIX locks are removed on any close of this file.
                let _ = host.mysql_process_lock(0, false);
            }
        }""")
