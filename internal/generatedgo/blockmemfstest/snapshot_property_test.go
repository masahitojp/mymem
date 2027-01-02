// Package blockmemfstest exercises the public filesystem API outside the
// regenerated code tree, without linking the translated MySQL packages.
package blockmemfstest

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/prepared"
	"pgregory.net/rapid"
)

const maxHandles = 6

var names = []string{"a", "b", "c"}

type operation struct {
	kind, name, dest string
	slot, offset     int
	data             []byte
}

func create(name string) operation { return operation{kind: "create", name: name} }
func write(slot int, value string) operation {
	return operation{kind: "write", slot: slot, data: []byte(value)}
}
func cut() operation { return operation{kind: "cut"} }

var overwrite = []operation{
	create("a"), write(0, "A"), create("b"), write(1, "B"),
	{kind: "rename", name: "a", dest: "b"}, cut(),
}

func TestBlockMemFSSnapshotTraces(t *testing.T) {
	t.Run("overwrite", func(t *testing.T) {
		replay(t, slices.Concat(overwrite, []operation{write(1, "X"), write(0, "C"), cut(), write(0, "D")}))
	})
	t.Run("unlink-recreate", func(t *testing.T) {
		replay(t, []operation{create("a"), write(0, "old"), cut(), {kind: "remove", name: "a"}, cut(),
			create("a"), write(1, "new"), write(0, "gone"), {kind: "open", name: "a"}, cut(), write(2, "live")})
	})
	t.Run("failed operations", func(t *testing.T) {
		replay(t, []operation{create("a"), write(0, "keep"), create("a"), {kind: "open", name: "b"},
			{kind: "rename", name: "b", dest: "a"}, {kind: "remove", name: "b"}, cut()})
	})
}

func operations() *rapid.Generator[[]operation] {
	gen := rapid.Custom(func(t *rapid.T) operation {
		op := operation{kind: rapid.SampledFrom([]string{"write", "create", "open", "rename", "remove", "cut"}).Draw(t, "kind")}
		switch op.kind {
		case "write":
			op.slot = rapid.IntRange(0, maxHandles-1).Draw(t, "slot")
			op.data = rapid.SliceOfN(rapid.Byte(), 1, 8).Draw(t, "data")
			op.offset = rapid.IntRange(0, 64-len(op.data)).Draw(t, "offset")
		case "create", "open", "rename", "remove":
			i := rapid.IntRange(0, len(names)-1).Draw(t, "index")
			op.name = names[i]
			if op.kind == "rename" {
				op.dest = names[(i+rapid.IntRange(1, len(names)-1).Draw(t, "delta"))%len(names)]
			}
		}
		return op
	})
	// Allow shrinking to the fixed prefix if it already exposes the fault.
	return rapid.SliceOfN(gen, 0, 18)
}

func TestBlockMemFSSnapshotProperties(t *testing.T) {
	// rapid v1.3 divides the count by five in short mode.
	checks := flag.Lookup("rapid.checks")
	old := checks.Value.String()
	n, err := strconv.Atoi(old)
	if err != nil || n < 1 {
		t.Fatalf("invalid rapid.checks=%q", old)
	}
	if testing.Short() && n < 5 {
		if err := checks.Value.Set("5"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = checks.Value.Set(old) })
	}
	gen := operations()
	for _, tc := range []struct {
		name   string
		prefix []operation
	}{
		{"general", []operation{create("a")}},
		{"overwrite", overwrite},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rapid.Check(t, func(r *rapid.T) {
				replay(r, slices.Concat(tc.prefix, gen.Draw(r, "operations")))
			})
		})
	}
}

type reporter interface {
	Fatalf(string, ...any)
}

type handle struct {
	file base.File
	id   int
}

type snapshot struct {
	root  *prepared.Root
	files map[string][]byte
}

// The only link between a name and an open handle is the model ID allocated
// at creation. Removing a name never destroys the bytes behind an old handle.
type model struct {
	t       reporter
	fsys    *base.BlockMemFS
	paths   map[string]int
	data    [][]byte
	handles []handle
	roots   []snapshot
	step    string
}

func replay(t reporter, ops []operation) {
	m := &model{t: t, fsys: base.NewBlockMemFS(), paths: map[string]int{}, step: "setup"}
	defer func() {
		for _, h := range m.handles {
			_ = h.file.Close()
		}
	}()
	m.expect(m.fsys.Mkdir("db", 0700), nil)
	for i, op := range ops {
		m.step = fmt.Sprintf("step %d %+v", i, op)
		switch op.kind {
		case "open", "create":
			m.open(op.name, op.kind == "create")
		case "rename":
			id, ok := m.paths[op.name]
			err := m.fsys.Rename("db/"+op.name, "db/"+op.dest)
			if ok {
				m.expect(err, nil)
				delete(m.paths, op.name)
				m.paths[op.dest] = id
			} else {
				m.expect(err, fs.ErrNotExist)
			}
		case "remove":
			err := m.fsys.Remove("db/" + op.name)
			if _, ok := m.paths[op.name]; ok {
				m.expect(err, nil)
				delete(m.paths, op.name)
			} else {
				m.expect(err, fs.ErrNotExist)
			}
		case "write":
			// A shorter replay may have fewer successful opens.
			m.write(m.handles[op.slot%len(m.handles)], op.offset, op.data)
		case "cut":
			if len(m.roots) < 3 {
				m.capture(false)
			}
		default:
			t.Fatalf("unknown operation %q", op.kind)
		}
		m.check()
	}
	m.freeze()
}

func (m *model) expect(err, want error) {
	if !errors.Is(err, want) {
		m.t.Fatalf("%s: got error %v, want %v", m.step, err, want)
	}
}

func (m *model) open(name string, create bool) {
	flags := os.O_RDWR
	if create {
		flags |= os.O_CREATE | os.O_EXCL
	}
	f, err := m.fsys.OpenFile("db/"+name, flags, 0600)
	id, exists := m.paths[name]
	if (create && exists) || (!create && !exists) {
		if f != nil {
			_ = f.Close()
			m.t.Fatalf("%s: unexpected handle", m.step)
		}
		if exists {
			m.expect(err, fs.ErrExist)
		} else {
			m.expect(err, fs.ErrNotExist)
		}
		return
	}
	m.expect(err, nil)
	if create {
		id = len(m.data)
		m.paths[name] = id
		m.data = append(m.data, nil)
	}
	// Keep the oldest descriptors, replacing only the newest at capacity.
	if len(m.handles) == maxHandles {
		m.expect(m.handles[maxHandles-1].file.Close(), nil)
		m.handles = m.handles[:maxHandles-1]
	}
	m.handles = append(m.handles, handle{f, id})
}

func (m *model) write(h handle, off int, data []byte) {
	n, err := h.file.WriteAt(bytes.Clone(data), int64(off))
	m.expect(err, nil)
	if n != len(data) {
		m.t.Fatalf("%s: short write %d/%d", m.step, n, len(data))
	}
	b := m.data[h.id]
	if end := off + len(data); end > len(b) {
		b = append(b, make([]byte, end-len(b))...)
	}
	copy(b[off:], data)
	m.data[h.id] = b
}

func (m *model) capture(freeze bool) {
	c := &prepared.Capture{}
	m.expect(c.BindRootSource(m.fsys.RootSource(), "guest"), nil)
	c.Request()
	capture := m.fsys.CutRootAt
	if freeze {
		capture = m.fsys.FreezeRootAt
	}
	m.expect(capture("db", "guest", c), nil)
	r, err := c.TakeRoot("guest")
	m.expect(err, nil)
	files := map[string][]byte{}
	for name, id := range m.paths {
		files[name] = bytes.Clone(m.data[id])
	}
	m.roots = append(m.roots, snapshot{r, files})
}

func (m *model) freeze() {
	// Even a trace that unlinked everything must exercise a sealed file.
	m.step = "prepare freeze"
	_, exists := m.paths["a"]
	m.open("a", !exists)
	m.check()
	h := m.handles[len(m.handles)-1]
	if len(m.data[h.id]) == 0 {
		m.write(h, 0, []byte("F"))
		m.check()
	}
	m.step = "freeze"
	m.capture(true)
	m.check()
	for i, h := range m.handles {
		m.step = fmt.Sprintf("after freeze: handle %d id %d", i, h.id)
		reachable := false
		for _, id := range m.paths {
			if h.id == id {
				reachable = true
			}
		}
		// Flip a byte so that a silently applied write is always observable.
		b := byte(1)
		if len(m.data[h.id]) > 0 {
			b = ^m.data[h.id][0]
		}
		if !reachable {
			m.write(h, 0, []byte{b})
			m.check()
			continue
		}
		if n, err := h.file.WriteAt([]byte{b}, 0); err == nil || n != 0 {
			m.t.Fatalf("%s: sealed write = (%d, %v)", m.step, n, err)
		}
		m.check()
		size := int64(0)
		if len(m.data[h.id]) == 0 {
			size = 1
		}
		if err := h.file.Truncate(size); err == nil {
			m.t.Fatalf("%s: sealed truncate succeeded", m.step)
		}
		m.check()
	}
}

func (m *model) checkBytes(label string, f io.ReaderAt, want []byte) {
	buf := make([]byte, len(want)+1)
	n, err := f.ReadAt(buf, 0)
	if n != len(want) || !errors.Is(err, io.EOF) || !bytes.Equal(buf[:n], want) {
		m.t.Fatalf("%s: %s read %x (n=%d err=%v), want %x and EOF", m.step, label, buf, n, err, want)
	}
}

func (m *model) check() {
	for _, name := range names {
		f, err := m.fsys.OpenFile("db/"+name, os.O_RDONLY, 0)
		if f != nil {
			defer f.Close()
		}
		id, ok := m.paths[name]
		if !ok {
			m.expect(err, fs.ErrNotExist)
			continue
		}
		m.expect(err, nil)
		m.checkBytes("path "+name, f, m.data[id])
	}
	for i, h := range m.handles {
		m.checkBytes(fmt.Sprintf("handle %d id %d", i, h.id), h.file, m.data[h.id])
	}
	for i, s := range m.roots {
		m.expect(s.root.Check("guest"), nil)
		var want []string
		for _, name := range names {
			if _, ok := s.files[name]; ok {
				want = append(want, name)
			}
		}
		if !slices.Equal(s.root.Dirs(), []string{"."}) || !slices.Equal(s.root.Names(), want) {
			m.t.Fatalf("%s: root %d dirs=%v names=%v, want [.] and %v", m.step, i, s.root.Dirs(), s.root.Names(), want)
		}
		for _, name := range want {
			f := s.root.File(name)
			if f == nil || f.Size() != int64(len(s.files[name])) {
				m.t.Fatalf("%s: root %d file %q missing or wrong size", m.step, i, name)
			}
			m.checkBytes(fmt.Sprintf("root %d file %s", i, name), f, s.files[name])
		}
	}
}
