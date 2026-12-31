//go:build !darwin && (!linux || 386 || arm || mips || mipsle || mips64 || mips64le || ppc64 || ppc64le || s390x)

package base

import (
	"errors"
	"os"
)

const imageRangesSupported = false

func mapImageRange(f *os.File, mem []byte, off uint64) error { return errors.ErrUnsupported }
