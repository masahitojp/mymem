package prepared

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

const forkSizeLimit = 3 * BlockSize

// Empty data denotes a resize to offset. Writes always contain at least one byte.
type forkEdit struct {
	target string
	offset int
	data   []byte
}

func (e forkEdit) String() string {
	if len(e.data) == 0 {
		return fmt.Sprintf("%s.resize(%d)", e.target, e.offset)
	}
	return fmt.Sprintf("%s.write(%d,%x)", e.target, e.offset, e.data)
}

func forkEdits(left string) *rapid.Generator[[]forkEdit] {
	edges := []int{0, 1, BlockSize - 1, BlockSize, BlockSize + 1, 2*BlockSize - 1, 2 * BlockSize, 2*BlockSize + 1}
	edit := rapid.Custom(func(t *rapid.T) forkEdit {
		e := forkEdit{target: rapid.SampledFrom([]string{left, "B"}).Draw(t, "branch")}
		if rapid.Bool().Draw(t, "interior") {
			e.offset = rapid.IntRange(0, forkSizeLimit).Draw(t, "offset")
		} else {
			e.offset = rapid.SampledFrom(edges).Draw(t, "edge")
		}
		if rapid.Bool().Draw(t, "write") {
			e.data = rapid.SliceOfN(rapid.ByteRange(1, 255), 1, 8).Draw(t, "data")
			e.offset = min(e.offset, forkSizeLimit-len(e.data))
		}
		return e
	})
	return rapid.SliceOfN(edit, 0, 6)
}

func ensureRapidTrials(t *testing.T) {
	t.Helper()
	// Keep at least one trial after rapid v1.3 divides checks by five.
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
}

func TestForkIsolationProperties(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after []forkEdit
	}{
		{"inherited boundary", nil, []forkEdit{{"G", BlockSize - 1, []byte{7, 8}}}},
		{"truncate and regrow", []forkEdit{{"A", BlockSize - 1, nil}, {"A", 2 * BlockSize, nil}}, []forkEdit{{"G", BlockSize, []byte{9}}}},
		{"same offsets", []forkEdit{{"A", 0, []byte{2}}, {"B", 0, []byte{3}}}, []forkEdit{{"G", 0, []byte{4}}, {"B", 0, []byte{5}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if failure := checkForkTree(tc.before, tc.after); failure != nil {
				t.Fatal(failure)
			}
		})
	}
	t.Run("generated", func(t *testing.T) {
		ensureRapidTrials(t)
		// Always fork B alongside A, then G from sealed A. Shrinking either
		// slice cannot orphan a branch or redirect an edit to another file.
		before, after := forkEdits("A"), forkEdits("G")
		var original string
		rapid.Check(t, func(r *rapid.T) {
			pre, post := before.Draw(r, "before seal A"), after.Draw(r, "after seal A")
			if failure := checkForkTree(pre, post); failure != nil {
				// rapid compares stack traces. This assertion site serves several
				// branches, so also preserve the failing operation and victim.
				if original == "" {
					original = failure.key
					t.Logf("original before=%v after=%v: %v", pre, post, failure)
				}
				if failure.key != original {
					r.SkipNow()
				}
				r.Fatalf("before=%v after=%v: %v", pre, post, failure)
			}
		})
	})
}

type forkVersion struct {
	name   string
	writer *FileStore
	frozen *FrozenFile
	want   []byte
}

func (v *forkVersion) fork(name string) *forkVersion {
	return &forkVersion{name: name, writer: v.frozen.Fork(NewRootSource(false)), want: bytes.Clone(v.want)}
}

// The model uses dense independent copies. Discard truncated bytes even
// when the Go slice still has capacity for them.
func (v *forkVersion) resize(size int) {
	if size < len(v.want) {
		v.want = v.want[:size:size]
	} else {
		v.want = append(v.want, make([]byte, size-len(v.want))...)
	}
}

type forkFailure struct {
	key    string
	step   int
	detail string
}

func (f *forkFailure) Error() string { return fmt.Sprintf("%s step=%d %s", f.key, f.step, f.detail) }

type forkReader interface {
	io.ReaderAt
	Size() int64
}

func checkForkTree(before, after []forkEdit) *forkFailure {
	seed := make([]byte, 2*BlockSize)
	for i := range seed {
		seed[i] = byte(1 + i%251)
	}
	p := &forkVersion{name: "P", writer: NewFileStore(NewRootSource(false)), want: bytes.Clone(seed)}
	if n, err := p.writer.WriteAt(seed, 0); err != nil || n != len(seed) {
		return &forkFailure{"seed/write/P", 0, fmt.Sprintf("got (%d,%v) want (%d,nil)", n, err, len(seed))}
	}
	if !bytes.Equal(seed, p.want) {
		return &forkFailure{"seed/write/P/input", 0, "WriteAt modified the seed buffer"}
	}
	versions := []*forkVersion{p}
	buf := make([]byte, forkSizeLimit+1)
	step := 0
	check := func(action string) *forkFailure {
		step++
		for _, v := range versions {
			var file forkReader = v.writer
			if v.frozen != nil {
				file = v.frozen
			}
			key := action + "/" + v.name + "/"
			if size := file.Size(); size != int64(len(v.want)) {
				return &forkFailure{key + "size", step, fmt.Sprintf("got %d want %d", size, len(v.want))}
			}
			out := buf[:len(v.want)+1]
			// A skipped read must not pass by reusing the previous branch's bytes.
			for i, b := range v.want {
				out[i] = ^b
			}
			n, err := file.ReadAt(out, 0)
			if n != len(v.want) || err != io.EOF {
				return &forkFailure{key + "read", step, fmt.Sprintf("got (%d,%v) want (%d,EOF)", n, err, len(v.want))}
			}
			if !bytes.Equal(out[:n], v.want) {
				for i, want := range v.want {
					if out[i] != want {
						return &forkFailure{key + "content", step, fmt.Sprintf("offset=%d got %02x want %02x", i, out[i], want)}
					}
				}
			}
		}
		return nil
	}
	seal := func(v *forkVersion) *forkFailure {
		image, err := v.writer.Seal()
		if err != nil || image == nil {
			return &forkFailure{"seal/" + v.name + "/result", step + 1, fmt.Sprintf("image nil=%t err=%v", image == nil, err)}
		}
		v.frozen = image
		v.want = bytes.Clone(v.want)
		if f := check("seal/" + v.name); f != nil {
			return f
		}
		if n, err := v.writer.WriteAt([]byte{0}, 0); n != 0 || err == nil {
			return &forkFailure{"stale-write/" + v.name + "/result", step + 1, fmt.Sprintf("got (%d,%v) want (0,error)", n, err)}
		}
		if f := check("stale-write/" + v.name); f != nil {
			return f
		}
		if err := v.writer.Resize(0); err == nil {
			return &forkFailure{"stale-resize/" + v.name + "/result", step + 1, "expected resize rejection"}
		}
		if f := check("stale-resize/" + v.name); f != nil {
			return f
		}
		if second, err := v.writer.Seal(); err == nil || second != nil {
			return &forkFailure{"reseal/" + v.name + "/result", step + 1, fmt.Sprintf("image nil=%t err=%v", second == nil, err)}
		}
		return check("reseal/" + v.name)
	}
	if f := seal(p); f != nil {
		return f
	}
	a, b := p.fork("A"), p.fork("B")
	versions = append(versions, a, b)
	apply := func(phase string, left *forkVersion, edits []forkEdit) *forkFailure {
		if f := check(phase + "/fork"); f != nil {
			return f
		}
		for _, e := range edits {
			v := left
			if e.target == "B" {
				v = b
			}
			if e.target != v.name {
				panic("invalid branch: " + e.target)
			}
			op := "resize"
			if len(e.data) == 0 {
				if err := v.writer.Resize(int64(e.offset)); err != nil {
					return &forkFailure{phase + "/resize/" + e.target + "/result", step + 1, fmt.Sprintf("%v: %v", e, err)}
				}
				v.resize(e.offset)
			} else {
				op = "write"
				// Keep the generated trace and the reference model independent of the writer.
				input := bytes.Clone(e.data)
				if n, err := v.writer.WriteAt(input, int64(e.offset)); err != nil || n != len(e.data) {
					return &forkFailure{phase + "/write/" + e.target + "/result", step + 1, fmt.Sprintf("%v: got (%d,%v) want (%d,nil)", e, n, err, len(e.data))}
				}
				if !bytes.Equal(input, e.data) {
					return &forkFailure{phase + "/write/" + e.target + "/input", step + 1, fmt.Sprintf("%v: WriteAt changed input to %x", e, input)}
				}
				if end := e.offset + len(e.data); end > len(v.want) {
					v.resize(end)
				}
				copy(v.want[e.offset:], e.data)
			}
			if f := check(phase + "/" + op + "/" + e.target); f != nil {
				return f
			}
		}
		return nil
	}
	if f := apply("before", a, before); f != nil {
		return f
	}
	if f := seal(a); f != nil {
		return f
	}
	g := a.fork("G")
	versions = append(versions, g)
	return apply("after", g, after)
}
