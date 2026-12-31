package generatedgo

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
)

func TestICUResourceErrors(t *testing.T) {
	if root, err := prepareICU(fstest.MapFS{}); root != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing ICU files: %v", err)
	}
	_, first, _ := strings.Cut(strings.SplitN(icuManifest, "\n", 2)[0], "  ")
	bad := fstest.MapFS{"icu/" + strings.TrimSpace(first): {Data: []byte("corrupt")}}
	if root, err := prepareICU(bad); root != nil || err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("corrupt ICU file: %v", err)
	}
}

func TestICUConcurrentMounts(t *testing.T) {
	const name = "icudt77l/brkitr/word.brk"
	original, err := icuFiles.ReadFile("icu/" + name)
	if err != nil {
		t.Fatal(err)
	}
	mount := func(t *testing.T) base.File {
		t.Helper()
		fsys := base.NewBlockMemFS()
		handles, err := mountICU(fsys)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := handles.Close(); err != nil {
				t.Error(err)
			}
		})
		f, err := fsys.OpenFile(icuDir+"/"+name, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := f.Close(); err != nil {
				t.Error(err)
			}
		})
		return f
	}
	verify := func(t *testing.T, f base.File, want []byte) {
		t.Helper()
		got, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatal("unexpected ICU file content")
		}
	}
	t.Run("siblings", func(t *testing.T) {
		for i := 1; i <= 8; i++ {
			t.Run("write", func(t *testing.T) {
				t.Parallel()
				child, other := mount(t), mount(t)
				want := bytes.Clone(original)
				want[0] ^= byte(i)
				if _, err := child.WriteAt(want[:1], 0); err != nil {
					t.Fatal(err)
				}
				verify(t, child, want)
				verify(t, other, original)
			})
		}
	})
	verify(t, mount(t), original)
}
