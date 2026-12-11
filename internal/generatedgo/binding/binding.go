// Package binding connects the generated MySQL 8.4 guest to the mymem host contract.
package binding

import (
	"context"
	"io"
	"time"

	"github.com/masahitojp/mymem/internal/generatedgo"
	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/snapshot"
)

const GuestSHA256 = generatedgo.GuestSHA256

// StartGeneratedWithOptions starts the compiled generated-Go MySQL 8.4 guest.
func StartGeneratedWithOptions(
	ctx context.Context,
	restore *snapshot.Owned,
	timeout time.Duration,
	stderr io.Writer,
	opts host.StartOptions,
) (host.Service, error) {
	return generatedgo.StartMySQL84(ctx, restore, timeout, stderr, opts)
}
