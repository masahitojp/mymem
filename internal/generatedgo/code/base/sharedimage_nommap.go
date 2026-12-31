//go:build !unix

package base

import "os"

const mmapSupported = false

func mmapImage(f *os.File, ceiling int) ([]byte, error) {
	return nil, errNoMappings
}

func mmapShared(f *os.File, length int) ([]byte, error) {
	return nil, errNoMappings
}

func mmapAnonymous(length int) ([]byte, error) {
	return nil, errNoMappings
}

func munmap(mem []byte) error { return nil }

func ensureImageFits(n int) error { return nil }
