package base

import (
	"fmt"
	"math"
)

func heapLinearMemory(minBytes, capBytes uint64) ([]byte, error) {
	if minBytes > math.MaxInt {
		return nil, fmt.Errorf("a linear memory of %d bytes is larger than this host's address space", minBytes)
	}
	if capBytes > math.MaxInt {
		capBytes = minBytes
	}
	return make([]byte, minBytes, capBytes), nil
}
