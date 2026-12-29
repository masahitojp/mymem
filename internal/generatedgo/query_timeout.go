package generatedgo

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/masahitojp/mymem/internal/host"
)

// Called with the command gate locked. Publish the first failure before
// allowing any more admission. Closing the bridge reenters the gate, so
// do all transport and guest teardown separately, outside both locks.
func (s *mysql84Service) queryExpired(budget time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.failure != nil {
		return
	}
	s.failure = fmt.Errorf("%w after %s", host.ErrQueryTimeout, budget)
	close(s.failed)
	s.signalActiveLocked()
	go func() {
		_ = s.ln.Close()
		s.requestTerminate()
	}()
}

// Only installed on the server end of a host-created control pipe. The
// protocol-10 greeting precedes TLS and authentication. Bind the ID here,
// before the client can respond, even with concurrent external root logins.
// Buffer only the bounded prefix needed to find the ID. Never inspect SQL,
// the client response, or subsequent traffic.
type controlConn struct {
	net.Conn
	mu     sync.Mutex
	mark   func(int32) bool
	prefix []byte
}

func (c *controlConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	var err error
	if c.mark != nil {
		err = c.greeting(b)
	}
	c.mu.Unlock()
	if err != nil {
		_ = c.Close()
		return 0, err
	}
	return c.Conn.Write(b)
}

func (c *controlConn) Close() error {
	// A peer can disconnect before the entire ID has been written.
	err := c.Conn.Close()
	c.mu.Lock()
	c.discardGreeting()
	c.mu.Unlock()
	return err
}

var errControlGreeting = errors.New("invalid internal MySQL greeting or missing login session")

func (c *controlConn) greeting(b []byte) error {
	// 3-byte packet length, sequence, protocol, NUL-terminated server
	// version and 4-byte connection ID. Bound even a malformed version.
	const limit = 128
	c.prefix = append(c.prefix, b[:min(len(b), limit-len(c.prefix))]...)
	p := c.prefix
	if len(p) < 5 {
		return nil
	}
	size := int(p[0]) | int(p[1])<<8 | int(p[2])<<16
	if p[3] != 0 || size == 0 {
		return errControlGreeting
	}
	switch p[4] {
	case 0xff: // Initial ERR (e.g. capacity). Let the driver read it.
	case 10:
		end := bytes.IndexByte(p[5:], 0)
		if end < 0 || len(p) < 10+end {
			if len(p) == limit || len(p) >= 4+size {
				return errControlGreeting
			}
			return nil
		}
		if end == 0 || 10+end > 4+size || !c.mark(int32(binary.LittleEndian.Uint32(p[6+end:]))) {
			return errControlGreeting
		}
	default:
		return errControlGreeting
	}
	c.discardGreeting()
	return nil
}

func (c *controlConn) discardGreeting() {
	clear(c.prefix)
	c.prefix = nil
	c.mark = nil
}
