package prepared

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"syscall"
	"testing"

	"pgregory.net/rapid"
)

const storeLimit = 3 * BlockSize

type storeOp struct {
	kind     string
	off      int64
	relative bool
	length   int
	data     []byte
}

func (op storeOp) String() string {
	pos := fmt.Sprint(op.off)
	if op.relative {
		pos = fmt.Sprintf("EOF%+d", op.off)
	}
	switch op.kind {
	case "write":
		return fmt.Sprintf("write(%s,%x)", pos, op.data)
	case "read":
		return fmt.Sprintf("read(%s,%d)", pos, op.length)
	default:
		return fmt.Sprintf("resize(%s)", pos)
	}
}

// Keep EOF-relative positions symbolic until replay. Removing an earlier
// edit during shrinking can change the size against which they resolve.
func storeOps() *rapid.Generator[[]storeOp] {
	edges := []int64{0, 1, BlockSize - 1, BlockSize, BlockSize + 1, 2*BlockSize - 1, 2 * BlockSize, 2*BlockSize + 1, storeLimit}
	gen := rapid.Custom(func(t *rapid.T) storeOp {
		op := storeOp{kind: rapid.SampledFrom([]string{"resize", "write", "read"}).Draw(t, "operation")}
		switch rapid.IntRange(0, 2).Draw(t, "position") {
		case 0:
			op.off = rapid.SampledFrom(edges).Draw(t, "edge")
		case 1:
			op.relative = true
			op.off = rapid.Int64Range(-1, 1).Draw(t, "delta")
		case 2:
			op.off = rapid.Int64Range(0, storeLimit).Draw(t, "absolute")
		}
		switch op.kind {
		case "read":
			op.length = rapid.IntRange(0, 32).Draw(t, "length")
		case "write":
			op.data = rapid.SliceOfN(rapid.Byte(), 0, 32).Draw(t, "bytes")
			if !op.relative {
				op.off = min(op.off, int64(storeLimit-len(op.data)))
			}
		}
		return op
	})
	return rapid.SliceOfN(gen, 1, 12)
}

func TestFileStoreBoundaryProperties(t *testing.T) {
	read := func(off int64, n int) storeOp { return storeOp{kind: "read", off: off, length: n} }
	write := func(off int64, data ...byte) storeOp { return storeOp{kind: "write", off: off, data: data} }
	resize := func(n int64) storeOp { return storeOp{kind: "resize", off: n} }
	const b = BlockSize
	for _, tc := range []struct {
		name   string
		mapped bool
		ops    []storeOp
	}{
		{"exact and partial EOF", false, []storeOp{write(0, 1, 2, 3), read(1, 2), read(1, 3), read(3, 1), read(4, 1)}},
		{"empty operations", false, []storeOp{read(0, 0), write(0), write(b), read(b, 0), write(0, 7), read(1, 0), write(1), write(2)}},
		{"sparse boundary", false, []storeOp{write(b-1, 1, 2, 3), read(b-2, 4), write(b-1, 0, 4), read(b-1, 4)}},
		{"private tail", false, []storeOp{write(1, 1, 2, 3), resize(2), resize(4), read(1, 3)}},
		{"drop whole block", false, []storeOp{write(b-1, 7, 8, 9), resize(b), resize(b + 2), read(b-1, 3)}},
		{"mapped tail", true, []storeOp{resize(b - 1), resize(b + 1), read(b-1, 3)}},
		{"dirty and mapped", true, []storeOp{write(0, 0), read(b-1, 2), resize(b), write(b+1, 5), read(b-1, 3)}},
		{"invalid ranges", true, []storeOp{read(-1, 0), read(-1, 1), write(-1), write(-1, 1), resize(-1), write(math.MaxInt, 1), read(math.MaxInt, 1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if failure := checkStore(tc.mapped, tc.ops); failure != nil {
				t.Fatal(failure)
			}
		})
	}
	for _, route := range []string{"empty", "mapped"} {
		t.Run(route, func(t *testing.T) {
			ensureRapidTrials(t)
			ops := storeOps()
			var original string
			rapid.Check(t, func(r *rapid.T) {
				trace := ops.Draw(r, "operations")
				if failure := checkStore(route == "mapped", trace); failure != nil {
					if original == "" {
						original = failure.key
						t.Logf("original %v: %v", trace, failure)
					}
					if failure.key != original {
						r.SkipNow()
					}
					r.Fatalf("%v: %v", trace, failure)
				}
			})
		})
	}
}

type storeFailure struct {
	key, detail string
}

func (f *storeFailure) Error() string { return f.key + ": " + f.detail }

func checkStore(mapped bool, ops []storeOp) *storeFailure {
	f := NewFileStore(NewRootSource(false))
	var backing, baseline, model []byte
	if mapped {
		baseline = make([]byte, BlockSize+1)
		for i := range baseline {
			baseline[i] = byte(1 + i%251)
		}
		backing, model = bytes.Clone(baseline), bytes.Clone(baseline)
		if err := f.BorrowMapping(backing); err != nil {
			return &storeFailure{"setup", err.Error()}
		}
	}
	buf := make([]byte, storeLimit+1)
	for i, op := range ops {
		off := op.off
		if op.relative {
			off = max(0, int64(len(model))+off)
			if op.kind == "resize" {
				off = min(off, storeLimit)
			}
			if len(op.data) > 0 {
				off = min(off, int64(storeLimit-len(op.data)))
			}
		}
		// Extreme offsets occur only in the directed cases. Check ranges before
		// converting to int, computing an end position or allocating a model.
		outcome := "ok"
		fail := func(field, detail string) *storeFailure {
			return &storeFailure{op.kind + "/" + outcome + "/" + field, fmt.Sprintf("step=%d %v resolved=%d %s", i+1, op, off, detail)}
		}
		switch op.kind {
		case "read":
			if class, field, why := checkStoreRead(f, model, buf[:op.length], off); why != "" {
				outcome = class
				return fail(field, why)
			}
		case "write":
			var wantErr error
			wantN := len(op.data)
			if off < 0 || off > int64(math.MaxInt)-int64(wantN) {
				outcome = "invalid"
				wantN, wantErr = 0, syscall.EFBIG
			}
			if wantErr == nil && wantN == 0 {
				outcome = "empty"
			}
			input := bytes.Clone(op.data)
			n, err := f.WriteAt(input, off)
			if n != wantN || err != wantErr {
				return fail("result", fmt.Sprintf("got (%d,%v) want (%d,%v)", n, err, wantN, wantErr))
			}
			if !bytes.Equal(input, op.data) {
				return fail("input", fmt.Sprintf("changed to %x", input))
			}
			if wantN > 0 {
				end := int(off) + wantN
				if end > len(model) {
					model = append(model, make([]byte, end-len(model))...)
				}
				copy(model[int(off):], op.data)
			}
		case "resize":
			var wantErr error
			if off < 0 {
				outcome = "invalid"
				wantErr = syscall.EINVAL
			} else if int(off) < len(model) {
				outcome = "shrink"
			} else if int(off) > len(model) {
				outcome = "grow"
			}
			if err := f.Resize(off); err != wantErr {
				return fail("result", fmt.Sprintf("got %v want %v", err, wantErr))
			}
			if wantErr == nil {
				next := make([]byte, int(off))
				copy(next, model)
				model = next
			}
		default:
			panic("unknown operation")
		}
		if got := f.Size(); got != int64(len(model)) {
			return fail("size", fmt.Sprintf("got %d want %d", got, len(model)))
		}
		if class, field, why := checkStoreRead(f, model, buf[:len(model)+1], 0); why != "" {
			return fail("contents/"+class+"/"+field, why)
		}
		if !bytes.Equal(backing, baseline) {
			return fail("mapping", "borrowed input changed")
		}
	}
	return nil
}

func checkStoreRead(f *FileStore, model, out []byte, off int64) (class, field, detail string) {
	// Classify from the model, so shrinking cannot replace a partial read
	// with a zero-byte EOF just because both expect io.EOF.
	var want []byte
	var wantErr error
	switch {
	case off < 0:
		class = "invalid"
		wantErr = syscall.EINVAL
	case len(out) == 0:
		class = "empty"
	case off >= int64(len(model)):
		class = "eof"
		wantErr = io.EOF
	default:
		class = "full"
		want = model[int(off):]
		want = want[:min(len(want), len(out))]
		if len(want) < len(out) {
			class = "partial"
			wantErr = io.EOF
		}
	}
	for i, b := range want {
		out[i] = ^b
	}
	n, err := f.ReadAt(out, off)
	if n != len(want) || err != wantErr {
		return class, "result", fmt.Sprintf("read(%d,%d) got (%d,%v) want (%d,%v)", off, len(out), n, err, len(want), wantErr)
	}
	if !bytes.Equal(out[:n], want) {
		for i, b := range want {
			if out[i] != b {
				return class, "bytes", fmt.Sprintf("offset=%d got %02x want %02x", off+int64(i), out[i], b)
			}
		}
	}
	return class, "", ""
}

func TestStoreReadFailureClasses(t *testing.T) {
	// Both reads succeed in the longer file but should return EOF in the model.
	f := NewFileStore(NewRootSource(false))
	if err := f.Resize(5); err != nil {
		t.Fatal(err)
	}
	model := make([]byte, 2)
	for _, tc := range []struct {
		off  int64
		want string
	}{{1, "partial"}, {2, "eof"}, {3, "eof"}} {
		class, field, detail := checkStoreRead(f, model, make([]byte, 2), tc.off)
		if class != tc.want || field != "result" {
			t.Errorf("offset %d: got %s/%s (%s), want %s/result", tc.off, class, field, detail, tc.want)
		}
	}
}
