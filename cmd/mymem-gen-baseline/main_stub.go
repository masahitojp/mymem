//go:build !mymem_generated_guest

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "mymem-gen-baseline requires -tags mymem_generated_guest")
	os.Exit(1)
}
