//go:build !linux && !darwin && !windows

package base

const guardedLinearMemory = false

func newLinearMemory(minBytes, limit uint64) (mem, reserve []byte, err error) { return nil, nil, nil }

func commitLinearMemory(reserve []byte, from, to uint64) error { return nil }

func decommitLinearMemory(reserve []byte, from, to uint64) error { return nil }

func releaseLinearMemory(mem []byte) {}

func linearMappingReservation([]byte) ([]byte, bool) { return nil, false }

func zeroLinearPages([]byte) bool { return false }
