package generatedgo

import (
	"bytes"
	"errors"
	"testing"

	"github.com/masahitojp/mymem/internal/generatedgo/code"
	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
)

func TestDarwinGuestMemory(t *testing.T) {
	newModule := func(mapAnonymous func(int) ([]byte, error)) *base.Module {
		t.Helper()
		mem, size := mapGuestMemory(mapAnonymous)
		if mem == nil {
			t.Fatal("expected a mapped guest")
		}
		t.Cleanup(func() {
			if err := base.UnmapMemory(mem); err != nil {
				t.Error(err)
			}
		})
		if len(mem) != linearMemoryCeiling || size != code.InitialMemoryBytes {
			t.Fatalf("ceiling = %d, initial size = %d", len(mem), size)
		}
		return code.NewWithMemory(base.NewWASI(base.WASIConfig{}), nil, nil, mem, size)
	}

	var anonymous []byte
	primary := newModule(func(n int) ([]byte, error) {
		var err error
		anonymous, err = base.MapMemory(n)
		return anonymous, err
	})
	if len(anonymous) == 0 || &primary.Memory[0] != &anonymous[0] {
		t.Fatal("Darwin did not use the anonymous mapping")
	}
	fallback := newModule(func(int) ([]byte, error) {
		return nil, errors.New("anonymous mapping unavailable")
	})
	if !bytes.Equal(primary.Memory[:code.InitialMemoryBytes], fallback.Memory[:code.InitialMemoryBytes]) {
		t.Fatal("anonymous and image-backed initialization differ")
	}
	pages := int32(code.InitialMemoryBytes >> 16)
	if base.MemoryGrow(primary, 1) != pages || base.MemorySize(fallback) != pages {
		t.Fatal("growth was not confined to the anonymous guest")
	}
	primary.Memory[code.InitialMemoryBytes] = 1
	if base.MemoryGrow(fallback, 1) != pages || fallback.Memory[code.InitialMemoryBytes] != 0 {
		t.Fatal("new guest pages must be private and zero-filled")
	}
}
