package base

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"
)

// ABI shared with wasix-command-gate.patch. The last argument is the
// session's post-command state on leave/ready, not a parsed SQL string.
const (
	commandLeave int32 = iota
	commandEnter
	loginStart
	loginReady
	cleanupStart
	cleanupDone
	eventStart
	eventDone
)
const (
	inTransaction = 1
	writeLocked   = 2
)

type commandSession struct {
	flags           int32
	ready, internal bool
	query           *queryDeadline
}

type queryDeadline struct {
	due   time.Time
	timer *time.Timer
}

// CommandGate belongs to one guest. No mutex is held across guest execution.
// A session is active during authentication, dispatch or cleanup. Reading
// the next packet on an idle connection does not hold up a snapshot.
type CommandGate struct {
	mu        sync.Mutex
	sessions  map[int32]*commandSession
	active    int
	workers   int // includes reservations made before event thread creation
	stopped   bool
	barrier   *commandBarrier
	budget    time.Duration
	onTimeout func()
	expired   bool
}

type commandBarrier struct {
	admin         *commandSession
	drained       chan struct{}
	resume        chan struct{}
	sealed        bool
	onCommandWait chan<- struct{}
}

// SessionState describes stable sessions while the gate is sealed.
type SessionState struct {
	Count                  int
	Transaction, WriteLock bool
	EventWorker            bool
}

// SetQueryTimeout is called before the guest starts. publish runs once under
// the gate lock. It must publish the failure synchronously, but must not
// reenter the gate, perform I/O or wait for guest teardown.
func (g *CommandGate) SetQueryTimeout(budget time.Duration, publish func()) {
	g.budget, g.onTimeout = budget, publish
}

// MarkInternal binds a trusted server greeting to this login only. An ID
// cannot be marked after authentication or carried over to its next owner.
func (g *CommandGate) MarkInternal(id int32) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	s := g.sessions[id]
	if s == nil || s.ready || s.internal || g.stopped || g.expired {
		return false
	}
	s.internal = true
	return true
}

func (g *CommandGate) armLocked(id, cmd int32) {
	s := g.sessions[id]
	if g.budget <= 0 || g.stopped || s.internal {
		return
	}
	switch cmd {
	case 3, 22, 23, 28: // COM_QUERY, COM_STMT_PREPARE, COM_STMT_EXECUTE, COM_STMT_FETCH
	default:
		return
	}
	q := &queryDeadline{due: time.Now().Add(g.budget)}
	s.query = q
	q.timer = time.AfterFunc(time.Until(q.due), func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.expireLocked(id, s, q)
	})
}

func (g *CommandGate) expireLocked(id int32, s *commandSession, q *queryDeadline) {
	// Stop cannot recall a callback which is already waiting for the mutex.
	if g.stopped || g.expired || g.sessions[id] != s || s.query != q {
		return
	}
	g.expired = true
	g.onTimeout()
	g.releaseLocked()
}

func (g *CommandGate) releaseLocked() {
	if b := g.barrier; b != nil {
		g.barrier = nil
		close(b.resume)
	}
}

func (g *CommandGate) stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	for _, s := range g.sessions {
		if s.query != nil {
			s.query.timer.Stop()
			s.query = nil
		}
	}
	g.releaseLocked()
}

// Pause prevents new dispatches, waits for current activity, then also
// freezes login and teardown. The private control connection stays pinned
// until Resume. Compare session identity, not just a reusable numeric ID.
func (g *CommandGate) Pause(ctx context.Context, id int32) (SessionState, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	var state SessionState
	if g.stopped || g.expired {
		return state, net.ErrClosed
	}
	if g.barrier != nil {
		return state, errors.New("command gate already paused")
	}
	admin := g.sessions[id]
	if admin == nil {
		return state, errors.New("snapshot control session missing")
	}
	b := &commandBarrier{admin: admin, resume: make(chan struct{})}
	g.barrier = b
	for g.active != 0 {
		b.drained = make(chan struct{})
		drained := b.drained
		g.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-drained:
		case <-b.resume:
		}
		g.mu.Lock()
		if g.barrier != b {
			return state, net.ErrClosed
		}
		if err := ctx.Err(); err != nil {
			g.releaseLocked()
			return state, err
		}
	}
	if g.sessions[id] != admin {
		g.releaseLocked()
		return state, errors.New("snapshot control session disconnected")
	}
	b.sealed = true
	state.Count = len(g.sessions)
	state.EventWorker = g.workers != 0
	for _, s := range g.sessions {
		if s == admin {
			continue
		}
		state.Transaction = state.Transaction || s.flags&inTransaction != 0
		state.WriteLock = state.WriteLock || s.flags&writeLocked != 0
	}
	return state, nil
}

// NotifyCommandWait closes ch on the next blocked dispatch of this pause.
// Install the one-shot observer before submitting the command under test.
func (g *CommandGate) NotifyCommandWait(ch chan<- struct{}) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.barrier.onCommandWait = ch
}

// Resume is local and independent of SQL, including after a failed admin query.
func (g *CommandGate) Resume() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.releaseLocked()
}

func (w *WasiStubs) Mysql_command_gate(m *Module, id, event, value int32) int32 {
	if b := w.inMemBridge(); b != nil {
		if b.Commands.event(id, event, value) {
			// Do not dispatch another command while the host closes transports.
			w.Terminate(m)
			w.endIfStopped()
		}
	}
	return 0
}

func (g *CommandGate) event(id, event, value int32) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for g.barrier != nil {
		b := g.barrier
		blocked := event == commandEnter && g.sessions[id] != b.admin ||
			b.sealed && (event == loginStart || event == cleanupStart || event == eventStart)
		if !blocked {
			break
		}
		if event == commandEnter && b.onCommandWait != nil {
			close(b.onCommandWait)
			b.onCommandWait = nil
		}
		g.mu.Unlock()
		<-b.resume
		g.mu.Lock()
	}
	switch event {
	case eventStart:
		// The scheduler can be OFF while an earlier job still owns locks.
		// Report busy instead of draining a job that may need a parked client.
		g.workers++
	case eventDone:
		g.workers--
	case loginStart:
		if g.sessions == nil {
			g.sessions = make(map[int32]*commandSession)
		}
		g.sessions[id] = &commandSession{}
		g.active++
	case commandEnter:
		if g.expired {
			return true
		}
		g.armLocked(id, value)
		g.active++
	case cleanupStart:
		g.active++
	case loginReady, commandLeave:
		s := g.sessions[id]
		s.ready = true
		s.flags = value
		if q := s.query; q != nil {
			// A delayed timer callback must not let an overdue command escape.
			q.timer.Stop()
			if !time.Now().Before(q.due) {
				g.expireLocked(id, s, q)
			}
			s.query = nil
		}
		g.active--
	case cleanupDone:
		// Failed authentication skips loginReady and cleanupStart.
		delete(g.sessions, id)
		g.active--
	}
	if b := g.barrier; b != nil && b.drained != nil && g.active == 0 {
		close(b.drained)
		b.drained = nil
	}
	return false
}
