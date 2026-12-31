//go:build unix

package base

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

const mmapSupported = true

func mmapImage(f *os.File, ceiling int) ([]byte, error) {
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if fi.Size() < int64(ceiling) {
		if err := ensureImageFits(ceiling); err != nil {
			return nil, err
		}
		if err := f.Truncate(int64(ceiling)); err != nil {
			return nil, fmt.Errorf("wasm2go: sizing the shared memory image: %w", err)
		}
	}
	mem, err := mapLinearMemory(int(f.Fd()), ceiling, syscall.MAP_PRIVATE|mapNoReserve)
	if err != nil {
		return nil, fmt.Errorf("wasm2go: mapping the shared memory image: %w", err)
	}
	return mem, nil
}

func mmapShared(f *os.File, length int) ([]byte, error) {
	mem, err := mapLinearMemory(int(f.Fd()), length, syscall.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("wasm2go: mapping the image for in-place build: %w", err)
	}
	return mem, nil
}

func mmapAnonymous(length int) ([]byte, error) {
	mem, err := mapLinearMemory(-1, length, syscall.MAP_PRIVATE|syscall.MAP_ANON|mapNoReserve)
	if err != nil {
		return nil, fmt.Errorf("wasm2go: mapping memory of the instance's own: %w", err)
	}
	return mem, nil
}

func munmap(mem []byte) error { return unmapLinearMemory(mem) }

var errImageLimit = errors.New("wasm2go: a memory image would be longer than the process may make a file (RLIMIT_FSIZE)")

func imageFits(n int) (bool, error) {
	var rl syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &rl); err != nil {
		return false, fmt.Errorf("wasm2go: the limit on the size of a file: %w", err)
	}
	return uint64(rl.Cur) >= uint64(n), nil
}

func ensureImageFits(n int) error {
	fits, err := imageFits(n)
	if err != nil {
		return err
	}
	if !fits {
		return errImageLimit
	}
	return nil
}
