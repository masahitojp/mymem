//go:build mymem_generated_guest

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/masahitojp/mymem/internal/generatedgo"
)

func main() {
	outPath := flag.String("out", "internal/generatedgo/cold_baseline.tar.gz", "output path for compressed cold baseline")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	start := time.Now()
	data, err := generatedgo.GenerateColdBaselineTarGz(ctx, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mymem-gen-baseline: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outPath, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "mymem-gen-baseline: write %s: %v\n", *outPath, err)
		os.Exit(1)
	}
	fmt.Printf("Generated %s (%d bytes) in %s\n", *outPath, len(data), time.Since(start).Round(time.Millisecond))
}
