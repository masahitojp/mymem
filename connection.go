package mymem

import (
	"context"
	"fmt"
	"net"
	"strconv"
)

// ConnectionInfo is a copy of the endpoint metadata, also available after Close.
type ConnectionInfo struct {
	Host                     string
	Port                     int
	User, Password, Database string
}

func (o Options) connectionInfo(port int) ConnectionInfo {
	a := o.account().Connection()
	return ConnectionInfo{Host: "127.0.0.1", Port: port, User: a.User, Password: a.Password, Database: a.Database}
}

// ServerUUID returns the immutable MySQL server UUID, even after Close or a
// consuming Snapshot. It does not contact the server or indicate liveness.
func (db *Database) ServerUUID() string { return db.serverUUID }

// ConnectionInfo returns endpoint metadata for a MySQL client. The metadata
// remains available after Close, but the endpoint is no longer usable.
func (db *Database) ConnectionInfo() ConnectionInfo { return db.info }

// DSN targets go-sql-driver/mysql. Interpolation supports parameters through the
// text protocol; it does not enable server-side prepared statements.
func (db *Database) DSN() string {
	c := db.info
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?interpolateParams=true", c.User, c.Password, net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), c.Database)
}

// DialContext opens a same-process MySQL wire connection to this database.
// Assign it to go-sql-driver/mysql Config.DialFunc for explicit opt-in. Only
// tcp/tcp4 and this database's exact ConnectionInfo endpoint are accepted.
// It does not complete a handshake. The caller owns the returned connection;
// driver deadlines/cancellation govern subsequent I/O. TCP remains available.
func (db *Database) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	db.mu.Lock()
	if err := ctx.Err(); err != nil {
		db.mu.Unlock()
		return nil, err
	}
	if err := db.invalidLocked(); err != nil {
		db.mu.Unlock()
		return nil, err
	}
	if db.closed || db.server == nil {
		db.mu.Unlock()
		return nil, hostError(ErrClosed, "closed", true)
	}
	// The service owns the admission/close interlock. A saturated dial
	// must not hold up Close or Snapshot while waiting for a free slot.
	server := db.server
	db.mu.Unlock()
	endpoint := net.JoinHostPort(db.info.Host, strconv.Itoa(db.info.Port))
	if (network != "tcp" && network != "tcp4") || address != endpoint {
		return nil, fmt.Errorf("mymem DialContext requires tcp/tcp4 endpoint %s", endpoint)
	}
	conn, err := server.DialContext(ctx)
	wrapped := hostError(err, "dial", false)
	if detail, ok := wrapped.(*HostError); ok {
		detail.Closed = detail.Code == "closed" || detail.Code == "unusable"
	}
	return conn, wrapped
}
