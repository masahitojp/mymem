//go:build darwin || linux

package base

import (
	"os"
	"syscall"
	"time"
)

const (
	hostPollIn  int16 = 0x1
	hostPollOut int16 = 0x4
	hostPollErr int16 = 0x8
	hostPollHup int16 = 0x10
)

type hostPoll struct {
	fd      int32
	events  int16
	revents int16
}

type hostName struct {
	name string
	typ  uint8
	ino  uint64
}

func hostDirListing(f File) (list []os.DirEntry, ok bool, err error) {
	var dir *os.File
	var names []hostName
	switch d := f.(type) {
	case *os.File:
		names, err = osFileDirents(d)
		dir = d
	default:
		return nil, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	list = make([]os.DirEntry, 0, len(names))
	for _, entry := range names {
		list = append(list, &hostDirEntry{dir: dir, name: entry.name, typ: entry.typ, ino: entry.ino})
	}
	return list, true, nil
}

type hostDirEntry struct {
	dir  *os.File
	name string
	typ  uint8
	ino  uint64
}

func (e *hostDirEntry) inode() uint64 { return e.ino }

func (e *hostDirEntry) Name() string { return e.name }
func (e *hostDirEntry) IsDir() bool  { return e.Type().IsDir() }
func (e *hostDirEntry) Type() os.FileMode {

	switch uint32(e.typ) << 12 {
	case syscall.S_IFDIR:
		return os.ModeDir
	case syscall.S_IFLNK:
		return os.ModeSymlink
	case syscall.S_IFIFO:
		return os.ModeNamedPipe
	case syscall.S_IFSOCK:
		return os.ModeSocket
	case syscall.S_IFCHR:
		return os.ModeDevice | os.ModeCharDevice
	case syscall.S_IFBLK:
		return os.ModeDevice
	case syscall.S_IFREG:
		return 0
	}

	fi, err := e.Info()
	if err != nil {
		return os.ModeIrregular
	}
	return fi.Mode().Type()
}

func (e *hostDirEntry) Info() (os.FileInfo, error) {
	return lstatAt(e.dir, e.name)
}

func hostHungUp(fd uintptr) bool {
	return hostReadyNow(int(fd), hostPollIn)&hostPollHup != 0
}

func hostReadyNow(fd int, events int16) int16 {
	set := [1]hostPoll{{fd: int32(fd), events: events}}
	for {
		_, errno := hostPollCall(set[:], 0)
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {

			return events
		}
		return set[0].revents
	}
}

const hostPolls = true

func hostWaitReady(fds []uintptr, wants []int, ready, hungUp []bool, until time.Time, wake int) error {
	set := make([]hostPoll, len(fds), len(fds)+1)
	for i, fd := range fds {
		set[i] = hostPoll{fd: int32(fd), events: hostPollIn}
		switch wants[i] {
		case hostWantRoom:
			set[i].events = hostPollOut
		case hostWantFailure:
			set[i].events = 0
		}
	}
	if wake >= 0 {
		set = append(set, hostPoll{fd: int32(wake), events: hostPollIn})
	}
	for {
		timeout := time.Duration(-1)
		if !until.IsZero() {
			timeout = max(time.Until(until), 0)
		}
		_, errno := hostPollCall(set, timeout)
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {
			return os.NewSyscallError("poll", errno)
		}
		found := false
		for i := range fds {
			if wants[i] == hostWantFailure && set[i].revents&(hostPollErr|hostPollHup) == 0 && set[i].revents != 0 {

				set[i].fd = -1
			} else if set[i].revents != 0 {
				ready[i], found = true, true
				if hungUp != nil {
					hungUp[i] = set[i].revents&hostPollHup != 0
				}
			}
		}
		if found || wake >= 0 && set[len(fds)].revents != 0 || timeout == 0 || !until.IsZero() && !time.Now().Before(until) {
			return nil
		}
	}
}

func hostWakeWrite(w int) error {
	for {
		_, err := syscall.Write(w, []byte{0})
		switch err {
		case syscall.EINTR:
			continue
		case nil, syscall.EAGAIN:
			return nil
		}
		return os.NewSyscallError("write", err)
	}
}

func hostWakeDrain(r int) error {
	var buf [64]byte
	for {
		n, err := syscall.Read(r, buf[:])
		switch {
		case err == syscall.EINTR || err == nil && n == len(buf):
			continue
		case err == nil, err == syscall.EAGAIN:
			return nil
		}
		return os.NewSyscallError("read", err)
	}
}
