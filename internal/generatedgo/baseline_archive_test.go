package generatedgo

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/prepared"
)

func TestColdBaselineOmitsOnlySpareRedo(t *testing.T) {
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	fsys := base.NewBlockMemFS()
	check(fsys.MkdirAll("db/data/#innodb_redo", 0700))
	check(fsys.MkdirAll("db/data/other/#innodb_redo", 0700))
	keep := []string{
		"#innodb_redo/#ib_redo0",
		"#innodb_redo/#ib_redo123",
		"#innodb_redo/#ib_redo_tmp",
		"#innodb_redo/#ib_redo1x_tmp",
		"#innodb_redo/#ib_redo12_tmp.bak",
		"#innodb_redo/unrelated_tmp",
		"other/#innodb_redo/#ib_redo12_tmp",
		"#ib_redo12_tmp",
	}
	spares := []string{"#innodb_redo/#ib_redo0_tmp", "#innodb_redo/#ib_redo456_tmp"}
	for _, name := range slices.Concat(keep, spares) {
		check(fsys.WriteFile("db/data/"+name, []byte(name), 0600))
	}
	capture := &prepared.Capture{}
	check(capture.BindRootSource(fsys.RootSource(), GuestSHA256))
	capture.Request()
	check(fsys.FreezeRootAt("db/data", GuestSHA256, capture))
	root, err := capture.TakeRoot(GuestSHA256)
	check(err)

	raw, err := encodeColdBaselineTarGz(root)
	check(err)
	again, err := encodeColdBaselineTarGz(root)
	check(err)
	if !bytes.Equal(raw, again) {
		t.Fatal("encoding the same root twice produced different archives")
	}
	for _, name := range spares {
		if root.File(name) == nil {
			t.Fatalf("encoder mutated source root: missing %s", name)
		}
	}
	got, err := loadColdBaselineTarGz(raw)
	check(err)
	slices.Sort(keep)
	if !slices.Equal(got.Names(), keep) {
		t.Fatalf("retained files: %v, want %v", got.Names(), keep)
	}
	for _, name := range keep {
		f := got.File(name)
		data := make([]byte, f.Size())
		_, err := f.ReadAt(data, 0)
		check(err)
		if string(data) != name {
			t.Errorf("changed contents of %s", name)
		}
	}
}

func TestEmbeddedColdBaselineRedo(t *testing.T) {
	root, err := loadColdBaselineTarGz(embeddedColdBaseline)
	if err != nil {
		t.Fatal(err)
	}
	active := regexp.MustCompile(`^#innodb_redo/#ib_redo[0-9]+$`)
	found := false
	for _, name := range root.Names() {
		if active.MatchString(name) && root.File(name).Size() > 0 {
			found = true
		}
		if strings.HasSuffix(name, "_tmp") && active.MatchString(strings.TrimSuffix(name, "_tmp")) {
			t.Errorf("embedded spare redo file: %s", name)
		}
	}
	if !found {
		t.Fatal("missing active redo in embedded cold baseline")
	}
}
