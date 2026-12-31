package generatedgo

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/prepared"
)

// MySQL looks under basedir/lib/private. Keep the resources outside the
// datadir so a snapshot neither copies nor replaces them.
const icuDir = "db/lib/private"

//go:embed icu/icudt77l
var icuFiles embed.FS

//go:embed icu/SHA256SUMS
var icuManifest string

// The inputs are immutable for the lifetime of this process, including
// failures such as an incomplete resource set.
var sharedICU = sync.OnceValues(func() (*prepared.Root, error) {
	return prepareICU(icuFiles)
})

func prepareICU(src fs.FS) (*prepared.Root, error) {
	fsys := base.NewBlockMemFS()
	for line := range strings.Lines(icuManifest) {
		digest, name, ok := strings.Cut(strings.TrimSpace(line), "  ")
		if !ok || !fs.ValidPath(name) || !strings.HasPrefix(name, "icudt77l/") {
			return nil, fmt.Errorf("invalid ICU manifest line %q", line)
		}
		data, err := fs.ReadFile(src, "icu/"+name)
		if err != nil {
			return nil, fmt.Errorf("read ICU data: %w", err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
			return nil, fmt.Errorf("ICU checksum mismatch for %s", name)
		}
		if err := fsys.WriteFile(icuDir+"/"+name, data, 0644); err != nil {
			return nil, err
		}
	}
	capture := &prepared.Capture{}
	if err := capture.BindRootSource(fsys.RootSource(), GuestSHA256); err != nil {
		return nil, err
	}
	capture.Request()
	if err := fsys.FreezeRootAt(icuDir, GuestSHA256, capture); err != nil {
		return nil, err
	}
	return capture.TakeRoot(GuestSHA256)
}

func mountICU(fsys *base.BlockMemFS) (*base.PreparedFiles, error) {
	root, err := sharedICU()
	if err != nil {
		return nil, err
	}
	return base.MapPreparedHandles(fsys, []prepared.Entry{{Root: root}}, icuDir)
}
