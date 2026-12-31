//go:build unix && !linux && !darwin

package base

import "syscall"

func mapLinearMemory(fd, length, flags int) ([]byte, error) {
	return syscall.Mmap(fd, 0, length, syscall.PROT_READ|syscall.PROT_WRITE, flags)
}

func unmapLinearMemory(mem []byte) error { return syscall.Munmap(mem[:cap(mem)]) }
