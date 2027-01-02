package host

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/masahitojp/mymem/internal/snapshot"
)

var ErrQueryTimeout = errors.New("query timeout")

// MySQL needs one transport for the reserved administrator and one for
// mysqld to reject the next handshake with its own 1040 and counters.
// Neither changes the reported max_connections.
const MySQLTransportHeadroom = 2

// MySQLAdmissionWait bounds turnover at each full transport gate.
const MySQLAdmissionWait = 50 * time.Millisecond

// Service is the private owner-facing host contract. SQL and management callers
// share the factory while each implementation retains its own execution join.
type Service interface {
	ServerUUID() string
	Port() int
	DialContext(context.Context) (net.Conn, error)
	Close(context.Context) error
	CloseWithStopped(context.Context, func(error)) error
	DisconnectState() (int, <-chan struct{}, <-chan struct{}, <-chan struct{})
	SnapshotHeap(context.Context, bool) (*snapshot.Owned, bool, error)
	SnapshotKeep(context.Context) (*snapshot.Owned, error)
	Snapshot(context.Context, string, bool) (bool, error)
	Active() int
	Capacity() int
	Busy() bool
	Failure() error
	Done() <-chan struct{}
	RuntimePID() int
	SnapshotCapable() bool
	DisposalComplete() bool
	CaptureDebt() error
}
