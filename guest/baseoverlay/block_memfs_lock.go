package base

import "syscall"

var _ stoppableLockFS = (*BlockMemFS)(nil)

// Flock binds MyISAM-style advisory locks to the open file description.
func (fsys *BlockMemFS) Flock(f File, how int) error {
	return fsys.flockUntil(f, how, nil)
}

func (fsys *BlockMemFS) flockUntil(f File, how int, stop <-chan struct{}) error {
	file, ok := f.(*blockMemFile)
	if !ok || file.fsys != fsys {
		return syscall.EBADF
	}
	mode := how &^ flockNonblock
	if mode != flockUnlock && mode != flockShared && mode != flockExclusive {
		return syscall.EINVAL
	}
	fsys.mu.Lock()
	defer fsys.mu.Unlock()
	if file.lockClosed {
		return syscall.EBADF
	}
	if mode == flockUnlock {
		file.clearFlockLocked()
		return nil
	}
	node := file.node
	if held := node.flockOwners[file]; held == mode {
		return nil
	}
	file.clearFlockLocked()
	for lockConflicts(node.flockOwners, file, mode) {
		if how&flockNonblock != 0 {
			return syscall.EAGAIN
		}
		if node.flockChanged == nil {
			node.flockChanged = make(chan struct{})
		}
		changed := node.flockChanged
		fsys.mu.Unlock()
		select {
		case <-changed:
		case <-stop:
			fsys.mu.Lock()
			return errLockWaitLeft
		}
		fsys.mu.Lock()
		if file.lockClosed {
			return syscall.EBADF
		}
	}
	select {
	case <-stop:
		return errLockWaitLeft
	default:
	}
	if node.flockOwners == nil {
		node.flockOwners = make(map[*blockMemFile]int)
	}
	node.flockOwners[file] = mode
	return nil
}

func (f *blockMemFile) clearFlockLocked() {
	if _, held := f.node.flockOwners[f]; held {
		delete(f.node.flockOwners, f)
		f.node.signalFlockLocked()
	}
}

func (n *blockMemNode) signalFlockLocked() {
	if n.flockChanged != nil {
		close(n.flockChanged)
		n.flockChanged = nil
	}
}

func lockConflicts[T comparable](owners map[T]int, owner T, mode int) bool {
	for current, held := range owners {
		if current != owner && (held == flockExclusive || mode == flockExclusive) {
			return true
		}
	}
	return false
}

// Mysql_fd_lock_process is the MySQL WASIX32 bridge for whole-file record
// locking. The port's InnoDB call always passes wait=0. Owners are guest
// processes, and closing any descriptor of the same file removes their lock.
func (w *WasiStubs) Mysql_fd_lock_process(_ *Module, fd, mode, wait int32) int32 {
	if mode < 0 || mode > 2 || wait < 0 || wait > 1 {
		return -_wasiEINVAL
	}
	if wait != 0 {
		return -_wasiENOTSUP
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	open := w.openLocked(fd)
	if open == nil {
		return -_wasiEBADF
	}
	file, ok := open.f.(*blockMemFile)
	if !ok || !open.regular {
		return -_wasiENOTSUP
	}
	if (mode == flockExclusive && open.noWrite) || (mode == flockShared && open.noRead) {
		return -_wasiEBADF
	}
	file.fsys.mu.Lock()
	defer file.fsys.mu.Unlock()
	node := file.node
	if mode == 0 {
		delete(node.recordOwners, w)
		return 0
	}
	if lockConflicts(node.recordOwners, w, int(mode)) {
		return -_wasiEAGAIN
	}
	if node.recordOwners == nil {
		node.recordOwners = make(map[*WasiStubs]int)
	}
	node.recordOwners[w] = int(mode)
	return 0
}
