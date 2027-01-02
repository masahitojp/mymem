package live

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/diagnostic"
	"github.com/masahitojp/mymem/internal/forklimit"
	"pgregory.net/rapid"
)

const maxSteps = 12

// A trace describes requests, never observations from Endpoint. Closing is
// terminal. A replacement must reserve its slot before it can drain a client.
type liveModel struct {
	client, other, closed bool
	generation            uint64
}

func (m liveModel) choices() string {
	if m.closed {
		return ""
	}
	ops := "R?"
	if m.client {
		ops += "-"
	} else {
		ops += "+"
	}
	if m.other {
		ops += "F"
	} else {
		ops += "A"
	}
	return ops + "C"
}

func (m *liveModel) step(op byte) string {
	switch op {
	case '+':
		m.client = true
	case '-':
		m.client = false
	case 'A':
		m.other = true
	case 'F':
		m.other = false
	case 'C':
		m.closed = true
		m.client = false
	case 'R':
		if m.other {
			return "full"
		}
		if m.client {
			return "busy"
		}
		m.generation++
		return "replaced"
	}
	return string(op)
}

// Shrinking the slice deletes actions. Decode each remaining choice against
// the new prefix so a release never precedes its corresponding acquisition.
func drawTrace(t *rapid.T) string {
	var m liveModel
	var trace string
	for _, index := range rapid.SliceOfN(rapid.IntRange(0, 3), 1, maxSteps-1).Draw(t, "actions") {
		op := m.choices()[index]
		trace += string(op)
		m.step(op)
	}
	// An early close would discard the rest of the generated sequence.
	if rapid.Bool().Draw(t, "close") {
		trace += "C"
	}
	return trace
}

// These flags are global. Restore them before leaving the serial subtest.
func configureRapid(t *testing.T) {
	overrides := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { overrides[f.Name] = true })
	for _, opt := range []struct{ name, env, def string }{
		{"seed", "MYMEM_LIVE_SEED", "73"},
		{"checks", "MYMEM_LIVE_CASES", "16"},
	} {
		f := flag.Lookup("rapid." + opt.name)
		old := f.Value.String()
		value, ok := os.LookupEnv(opt.env)
		if !ok {
			value = opt.def
		}
		if overrides[f.Name] || os.Getenv("RAPID_"+strings.ToUpper(opt.name)) != "" {
			value = old
		}
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil || n == 0 || (opt.name == "checks" && n > 10000) {
			t.Fatalf("invalid %s=%q", f.Name, value)
		}
		// rapid v1.3 divides checks by five in short mode, rounding down.
		if opt.name == "checks" && testing.Short() {
			n = max(n, 5)
		}
		if err := f.Value.Set(strconv.FormatUint(n, 10)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Value.Set(old) })
		t.Logf("%s=%s", f.Name, f.Value)
	}
}

func TestLiveProperties(t *testing.T) {
	t.Log("+ connect, - disconnect, A acquire other slot, F free it, R reset, ? inspect, C close")
	if trace, ok := os.LookupEnv("MYMEM_LIVE_TRACE"); ok {
		checkTrace(t, trace)
		return
	}
	for _, trace := range []string{"+RR-?R", "+ARRFR-RR", "ARFRA+C", "RR+C"} {
		t.Run(trace, func(t *testing.T) { checkTrace(t, trace) })
	}
	t.Run("generated", func(t *testing.T) {
		configureRapid(t)
		// A shared assertion site is not enough to identify a failure. Keep
		// shrinking only when the same operation, outcome and invariant fail.
		var original string
		rapid.Check(t, func(r *rapid.T) {
			trace := drawTrace(r)
			r.Logf("MYMEM_LIVE_TRACE=%q", trace)
			if failure := runTrace(r, trace); failure != nil {
				if original == "" {
					original = failure.key
					t.Logf("original: %s", failure.detail)
				}
				if failure.key != original {
					r.SkipNow()
				}
				r.Fatal(failure.detail)
			}
		})
	})
}

type violation struct{ key, detail string }

func checkTrace(t *testing.T, trace string) {
	if failure := runTrace(t, trace); failure != nil {
		t.Fatal(failure.detail)
	}
}

func runTrace(t fixtureT, trace string) *violation {
	if len(trace) == 0 || len(trace) > maxSteps {
		t.Fatalf("expected 1..%d actions, got %q", maxSteps, trace)
	}
	var plan liveModel
	for i := range len(trace) {
		if strings.IndexByte(plan.choices(), trace[i]) < 0 {
			t.Fatalf("invalid action at step %d in %q", i+1, trace)
		}
		plan.step(trace[i])
	}

	p, _ := forklimit.New(2)
	t.Cleanup(func() {
		if _, n := p.Usage(); n != 0 {
			t.Fatalf("%q cleanup: occupied=%d, want 0", trace, n)
		}
	})
	// Reserve distinct addresses up front, including on each shrink attempt.
	children := make([]*echoChild, 1+plan.generation)
	for i := range children {
		children[i] = echo(t)
	}
	e := newEndpoint(t, limitedFactory(t, p, children...))
	port := e.Port()
	var conn net.Conn
	var other *forklimit.Lease
	t.Cleanup(func() {
		if other != nil {
			other.Settle(nil)
		}
	})
	var m liveModel
	for i := range len(trace) {
		op := trace[i]
		outcome := m.step(op)
		at := fmt.Sprintf("trace=%q step=%d expected=%s", trace, i+1, outcome)
		mismatch := func(field string, got, want any) *violation {
			return &violation{outcome + "/" + field, fmt.Sprintf("%s %s=%+v want %+v", at, field, got, want)}
		}
		switch op {
		case '+':
			conn = connected(t, e)
			exchange(t, conn, []byte("ready"))
		case '-':
			if err := conn.Close(); err != nil {
				t.Fatal(at, err)
			}
			conn = nil
			waitActive(t, e, 0)
		case 'A':
			lease, err := p.TryAcquire(false)
			if err != nil {
				t.Fatal(at, err)
			}
			other = lease
			if err := other.Activate(); err != nil {
				t.Fatal(at, err)
			}
		case 'F':
			other.Settle(nil)
			other = nil
		case 'C':
			if err := e.Close(); err != nil {
				t.Fatal(at, err)
			}
		case 'R':
			drain := time.Second
			if m.client {
				drain = 5 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err := e.Reset(ctx, drain)
			cancel()
			// Keep distinct failure sites: rapid matches stack traces during shrinking.
			switch outcome {
			case "full":
				if !errors.Is(err, forklimit.ErrFull) {
					t.Fatalf("%s got %v", at, err)
				}
			case "busy":
				var d *diagnostic.Error
				if !errors.As(err, &d) || d.Code != "busy" || d.Stage != "live_drain" {
					t.Fatalf("%s got %v", at, err)
				}
			case "replaced":
				if err != nil {
					t.Fatal(at, err)
				}
			}
			if m.client {
				exchange(t, conn, []byte("still connected"))
			}
		}
		want := Status{State: "ready", Generation: m.generation}
		uuid := children[m.generation].Address()
		slots := 1
		if m.client {
			want.ActiveConnections = 1
		}
		if m.closed {
			want.State = "closed"
			uuid = ""
			slots = 0
		}
		if m.other {
			slots++
		}
		got := e.Status()
		if got.Generation != want.Generation {
			return mismatch("generation", got.Generation, want.Generation)
		}
		if got.State != want.State {
			return mismatch("state", got.State, want.State)
		}
		if got.ActiveConnections != want.ActiveConnections {
			return mismatch("connections", got.ActiveConnections, want.ActiveConnections)
		}
		if got.CleanupError != "" {
			t.Fatal(at, got.CleanupError)
		}
		id := Identity{State: want.State, Generation: m.generation, ServerUUID: uuid}
		if got := e.Identity(); got != id {
			return mismatch("identity", got, id)
		}
		if got := e.Port(); got != port {
			return mismatch("port", got, port)
		}
		if _, got := p.Usage(); got != slots {
			return mismatch("occupied", got, slots)
		}
	}
	if !m.closed {
		if err := e.Close(); err != nil {
			t.Fatalf("%q teardown: %v", trace, err)
		}
	}
	return nil
}
