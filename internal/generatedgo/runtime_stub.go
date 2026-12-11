//go:build !mymem_generated_guest

package generatedgo

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/snapshot"
)

// GuestSHA256 is replaced by guest_identity_generated.go after scripts/translate_guest.sh runs.
const GuestSHA256 = "mymem-guest-not-generated"

// StartMySQL84 requires the generated MySQL 8.4.13 Go guest under internal/generatedgo/code.
func StartMySQL84(
	_ context.Context,
	_ *snapshot.Owned,
	_ time.Duration,
	_ io.Writer,
	_ host.StartOptions,
) (host.Service, error) {
	return nil, errors.New("mymem generated MySQL 8.4 guest is not built; run scripts/build_guest.sh and scripts/translate_guest.sh, then build with -tags mymem_generated_guest")
}
