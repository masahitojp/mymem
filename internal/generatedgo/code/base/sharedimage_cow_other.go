//go:build !linux || 386 || arm || mips || mipsle || mips64 || mips64le || ppc64 || ppc64le || s390x

package base

import (
	"errors"
	"os"
)

const cowSupported = false

func writeImage(mem []byte, runs []pageRun, length int) (*memImage, error) {
	return nil, errors.ErrUnsupported
}

func remapImage(f *os.File, mem []byte) error { return errors.ErrUnsupported }

func remapUncharged() (bool, error) { return false, nil }

func privatePages(mem []byte) (runs []pageRun, total uint64, ok bool, err error) {
	return nil, 0, false, nil
}
