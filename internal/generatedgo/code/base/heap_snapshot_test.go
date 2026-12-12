package base

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/masahitojp/mymem/internal/prepared"
)

func TestHeapOwnershipAcrossGenerations(t *testing.T) {
	fs := NewBlockMemFS()
	fs.MkdirAll("mariadb", 0700)
	f, _ := fs.OpenFile("mariadb/data", os.O_CREATE|os.O_RDWR, 0600)
	original := bytes.Repeat([]byte{7}, 2*prepared.BlockSize+3)
	f.WriteAt(original, 0)
	f.Truncate(4 * prepared.BlockSize)
	image, e := fs.FreezeHeap("guest")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte{9}, 0); e == nil {
		t.Fatal("producer remains mutable")
	}
	for gen := 0; gen < 10; gen++ {
		child := NewBlockMemFS()
		if _, e = mapHeap(child, image, "mariadb"); e != nil {
			t.Fatal(e)
		}
		cf, _ := child.OpenFile("mariadb/data", os.O_RDWR, 0600)
		cf.WriteAt([]byte{byte(gen + 20)}, prepared.BlockSize-1)
		cf.Truncate(prepared.BlockSize + 1)
		cf.Truncate(4 * prepared.BlockSize)
		buf := make([]byte, 1)
		image.File("data").ReadAt(buf, prepared.BlockSize-1)
		if buf[0] != 7 && gen == 0 {
			t.Fatal("parent changed")
		}
		if e := image.Verify("guest"); e != nil {
			t.Fatal("child mutated parent", e)
		}
		next, e := child.FreezeHeap("guest")
		if e != nil {
			t.Fatal(e)
		}
		if e = next.Verify("guest"); e != nil {
			t.Fatal(e)
		}
		tail := make([]byte, 4*prepared.BlockSize-(prepared.BlockSize+1))
		next.File("data").ReadAt(tail, prepared.BlockSize+1)
		if !bytes.Equal(tail, make([]byte, len(tail))) {
			t.Fatal("ancestor tail leaked")
		}
		image = next
	}
}
func TestHeapFreezeFailureAndIdentityOracle(t *testing.T) {
	fs := NewBlockMemFS()
	fs.WriteFile("mariadb/f", []byte("abc"), 0600)
	_, e := fs.freezeHeap("guest", func(*prepared.Heap) (*prepared.Heap, error) { return nil, errors.New("injected freeze failure") })
	if e == nil {
		t.Fatal("failure hidden")
	}
	fs = NewBlockMemFS()
	fs.WriteFile("mariadb/f", []byte("abc"), 0600)
	h, e := fs.FreezeHeap("guest")
	if e != nil {
		t.Fatal(e)
	}
	if e = h.Verify("old guest"); e == nil {
		t.Fatal("old identity accepted")
	}
}

func TestHeapTargetCorruptionOracle(t *testing.T) {
	fs := NewBlockMemFS()
	fs.WriteFile("mariadb/f", []byte("abc"), 0600)
	_, e := fs.freezeHeap("guest", func(h *prepared.Heap) (*prepared.Heap, error) {
		data := make([]byte, prepared.BlockSize)
		copy(data, "bad")
		block, err := prepared.TakeBlock(data, 3)
		if err != nil {
			return nil, err
		}
		f, err := prepared.NewHeapFile(3, []prepared.Block{block}, h.File("f").Digest())
		if err != nil {
			return nil, err
		}
		return prepared.NewHeap(h.Build(), h.Dirs(), map[string]*prepared.HeapFile{"f": f})
	})
	if e == nil {
		t.Fatal("corrupt transferred target accepted")
	}
}

// Exercise actual BlockMemFS/FD/relative-open -> Capture -> Root -> mapRoot wiring.
func TestRootFDAndGenerationIsolation(t *testing.T) {
	fs := NewBlockMemFS()
	fs.MkdirAll("mariadb", 0700)
	fd, e := fs.OpenFile("mariadb/f", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	fd.WriteAt([]byte("original"), 0)
	dirfd, _ := fs.OpenFile("mariadb", os.O_RDONLY, 0)
	dir, e := fs.PinDirectory(dirfd)
	if e != nil {
		t.Fatal(e)
	}
	c := &prepared.Capture{}
	if e = c.BindRootSource(fs.RootSource(), "guest"); e != nil {
		t.Fatal(e)
	}
	c.Request()
	if e = fs.FreezeRoot("guest", c); e != nil {
		t.Fatal(e)
	}
	r, e := c.TakeRoot("guest")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = fd.WriteAt([]byte{1}, 0); e == nil {
		t.Fatal("old FD writable")
	}
	if e = fd.Truncate(0); e == nil {
		t.Fatal("old FD truncate")
	}
	if _, e = dir.OpenFile("f", os.O_TRUNC|os.O_RDWR, 0600); e == nil {
		t.Fatal("relative truncation writable")
	}
	for generation := 0; generation < 10; generation++ {
		child := NewBlockMemFS()
		if _, e = mapRoot(child, r, "mariadb"); e != nil {
			t.Fatal(e)
		}
		f, e := child.OpenFile("mariadb/f", os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		f.WriteAt([]byte{byte(generation)}, prepared.BlockSize-1)
		f.Truncate(prepared.BlockSize + 1)
		f.Truncate(3 * prepared.BlockSize)
		p := make([]byte, 8)
		if _, e = r.File("f").ReadAt(p, 0); e != nil || string(p) != "original" {
			t.Fatal("parent changed", e)
		}
		next := &prepared.Capture{}
		next.BindRootSource(child.RootSource(), "guest")
		next.Request()
		if e = child.FreezeRoot("guest", next); e != nil {
			t.Fatal(e)
		}
		r, e = next.TakeRoot("guest")
		if e != nil {
			t.Fatal(e)
		}
		tail := make([]byte, 2*prepared.BlockSize-1)
		r.File("f").ReadAt(tail, prepared.BlockSize+1)
		if !bytes.Equal(tail, make([]byte, len(tail))) {
			t.Fatal("tail leaked")
		}
	}
}

func TestFreezeRootAtCustomDir(t *testing.T) {
	fs := NewBlockMemFS()
	if err := fs.MkdirAll("db/data/sub", 0755); err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile("db/data/sub/ibd", []byte("page-v1"), 0600); err != nil {
		t.Fatal(err)
	}
	c := &prepared.Capture{}
	if err := c.BindRootSource(fs.RootSource(), "mysql84"); err != nil {
		t.Fatal(err)
	}
	c.Request()
	if err := fs.FreezeRootAt("db/data", "mysql84", c); err != nil {
		t.Fatal(err)
	}
	root, err := c.TakeRoot("mysql84")
	if err != nil {
		t.Fatal(err)
	}
	child := NewBlockMemFS()
	if err := child.MkdirAll("db/data", 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := MapPreparedHandles(child, []prepared.Entry{{Root: root}}, "db/data"); err != nil {
		t.Fatal(err)
	}
	f, err := child.OpenFile("db/data/sub/ibd", os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 7)
	if _, err := f.ReadAt(buf, 0); err != nil || string(buf) != "page-v1" {
		t.Fatalf("got %q %v", buf, err)
	}
	if _, err := f.WriteAt([]byte("page-v2"), 0); err != nil {
		t.Fatal(err)
	}
	f.Close()
	orig := make([]byte, 7)
	if _, err := root.File("sub/ibd").ReadAt(orig, 0); err != nil || string(orig) != "page-v1" {
		t.Fatalf("parent mutated: %q %v", orig, err)
	}
}
