package generatedgo

import (
	"io"
	"os"
	"testing"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
)

func TestInstallServerUUID(t *testing.T) {
	fsys := base.NewBlockMemFS()
	if err := fsys.MkdirAll("db/data", 0700); err != nil {
		t.Fatal(err)
	}
	read := func() string {
		t.Helper()
		f, err := fsys.OpenFile(autoCNF, os.O_RDONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	// A clean template may omit auto.cnf. A captured datadir includes it.
	var previous string
	for range 2 {
		uuid, err := installServerUUID(fsys)
		if err != nil {
			t.Fatal(err)
		}
		got := read()
		if got != "[auto]\nserver-uuid="+uuid+"\n" || !serverUUIDFile.MatchString(got) || got == previous {
			t.Fatalf("unexpected auto.cnf: %q", got)
		}
		previous = got
	}
	for _, input := range []string{"", "[auto]\nserver-uuid=invalid\n", previous + "extra=value\n"} {
		if err := fsys.WriteFile(autoCNF, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := installServerUUID(fsys); err == nil {
			t.Fatalf("accepted %q", input)
		}
		if read() != input {
			t.Fatal("overwrote unexpected auto.cnf")
		}
	}
}

func TestInstallServerUUIDReadFailure(t *testing.T) {
	fsys := base.NewBlockMemFS()
	if err := fsys.MkdirAll(autoCNF, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := installServerUUID(fsys); err == nil {
		t.Fatal("expected directory read failure")
	}
	info, err := fsys.Stat(autoCNF)
	if err != nil || !info.IsDir() {
		t.Fatalf("auto.cnf directory not preserved: %v", err)
	}
}
