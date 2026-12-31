//go:build linux && !386 && !arm && !mips && !mipsle && !mips64 && !mips64le && !ppc64 && !ppc64le && !s390x

package base

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const cowSupported = true

func memfdCreate() uintptr {
	if runtime.GOARCH == "amd64" {
		return 319
	}
	return 279
}

func newImageFile() (*os.File, error) {
	name := []byte("wasm2go-image\x00")
	const mfdCloexec = 1
	fd, _, errno := syscall.Syscall(memfdCreate(), uintptr(unsafe.Pointer(&name[0])), mfdCloexec, 0)
	if errno == syscall.ENOSYS {
		return nil, nil
	}
	if errno != 0 {
		return nil, fmt.Errorf("wasm2go: memory image: memfd_create: %w", errno)
	}
	return os.NewFile(fd, "wasm2go-image"), nil
}

func writeImage(mem []byte, runs []pageRun, length int) (*memImage, error) {
	fits, err := imageFits(length)
	if err != nil || !fits {
		return nil, err
	}
	f, err := makeImageFile(newImageFile)
	if err != nil || f == nil {
		return nil, err
	}
	if err := f.Truncate(int64(length)); err != nil {
		return nil, errors.Join(fmt.Errorf("wasm2go: sizing a memory image: %w", err), f.Close())
	}
	for _, r := range runs {
		if _, err := f.WriteAt(mem[r.from:r.to], int64(r.from)); err != nil {
			return nil, errors.Join(fmt.Errorf("wasm2go: memory image: %w", err), f.Close())
		}
	}
	return &memImage{f: f}, nil
}

func remapImage(f *os.File, mem []byte) error {
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(mem)))
	_, _, errno := syscall.Syscall6(syscall.SYS_MMAP, addr, uintptr(len(mem)),
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_FIXED|mapNoReserve, f.Fd(), 0)
	if errno != 0 {
		return fmt.Errorf("wasm2go: mapping a memory image in place: %w", errno)
	}
	return nil
}

func remapUncharged() (bool, error) {
	policy, err := os.ReadFile("/proc/sys/vm/overcommit_memory")
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("wasm2go: the overcommit policy: %w", err)
	}
	return strings.TrimSpace(string(policy)) != "2", nil
}

const (
	pagemapPresent = 1 << 63
	pagemapSwapped = 1 << 62
	pagemapFile    = 1 << 61
)

func privatePages(mem []byte) (runs []pageRun, total uint64, ok bool, err error) {
	if len(mem) == 0 {
		return nil, 0, true, nil
	}
	f, err := makeImageFile(func() (*os.File, error) { return os.Open("/proc/self/pagemap") })
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, fmt.Errorf("wasm2go: the page map: %w", err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			runs, total, ok, err = nil, 0, false, errors.Join(err, fmt.Errorf("wasm2go: the page map: %w", closeErr))
		}
	}()
	page := uint64(os.Getpagesize())
	start := uint64(uintptr(unsafe.Pointer(unsafe.SliceData(mem))))
	pages := (uint64(len(mem)) + page - 1) / page
	entries := make([]byte, 8*pages)
	if _, err := f.ReadAt(entries, int64(start/page*8)); err != nil {
		return nil, 0, false, fmt.Errorf("wasm2go: reading the page map: %w", err)
	}
	for i := range pages {
		e := binary.NativeEndian.Uint64(entries[8*i:])
		if e&(pagemapPresent|pagemapSwapped) == 0 || e&pagemapFile != 0 {
			continue
		}
		from, to := i*page, min((i+1)*page, uint64(len(mem)))
		total += to - from
		if n := len(runs); n > 0 && runs[n-1].to == from {
			runs[n-1].to = to
		} else {
			runs = append(runs, pageRun{from: from, to: to})
		}
	}
	return runs, total, true, nil
}
