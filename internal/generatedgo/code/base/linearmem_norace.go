//go:build (linux || darwin || windows) && !race

package base

func placedMapping(mmap func() ([]byte, error)) ([]byte, error) { return mmap() }
