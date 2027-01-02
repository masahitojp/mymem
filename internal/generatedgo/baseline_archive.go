package generatedgo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/prepared"
)

// GenerateColdBaselineTarGz runs a fresh MySQL 8.4 --initialize-insecure pass
// in BlockMemFS and serializes /db/data as a compact deterministic tar.gz archive
// suitable for //go:embed.
func GenerateColdBaselineTarGz(ctx context.Context, stderr io.Writer) ([]byte, error) {
	if len(embeddedErrmsgSys) == 0 {
		return nil, errors.New("embedded MySQL errmsg.sys is empty")
	}
	root, err := initColdBaselineLive(ctx, embeddedErrmsgSys, stderr)
	if err != nil {
		return nil, err
	}
	return encodeColdBaselineTarGz(root)
}

func encodeColdBaselineTarGz(root *prepared.Root) ([]byte, error) {
	var out bytes.Buffer
	gz, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	tw := tar.NewWriter(gz)

	dirs := append([]string(nil), root.Dirs()...)
	sort.Strings(dirs)
	for _, d := range dirs {
		clean := strings.TrimPrefix(path.Clean(d), "/")
		if clean == "" || clean == "." {
			continue
		}
		if err := tw.WriteHeader(&tar.Header{
			Name:     clean + "/",
			Typeflag: tar.TypeDir,
			Mode:     0700,
			ModTime:  time.Unix(0, 0),
		}); err != nil {
			return nil, err
		}
	}

	names := append([]string(nil), root.Names()...)
	sort.Strings(names)
	// MySQL 8.4 removes unused redo files on writable startup and creates
	// replacements as needed. Only omit spares from the freshly initialized
	// template. Keep the directory and every active redo file.
	spareRedo := regexp.MustCompile(`^#innodb_redo/#ib_redo[0-9]+_tmp$`)
	buf := make([]byte, 64*1024)
	for _, name := range names {
		if spareRedo.MatchString(name) {
			continue
		}
		f := root.File(name)
		if f == nil {
			continue
		}
		clean := strings.TrimPrefix(path.Clean(name), "/")
		size := f.Size()
		if err := tw.WriteHeader(&tar.Header{
			Name:     clean,
			Typeflag: tar.TypeReg,
			Mode:     0600,
			Size:     size,
			ModTime:  time.Unix(0, 0),
		}); err != nil {
			return nil, err
		}
		for off := int64(0); off < size; {
			chunk := int(min(int64(len(buf)), size-off))
			n, rerr := f.ReadAt(buf[:chunk], off)
			if n > 0 {
				if _, werr := tw.Write(buf[:n]); werr != nil {
					return nil, werr
				}
				off += int64(n)
			}
			if rerr != nil {
				if errors.Is(rerr, io.EOF) && off == size {
					break
				}
				return nil, fmt.Errorf("read %s at %d: %w", clean, off, rerr)
			}
		}
	}

	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func isAllZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

func loadColdBaselineTarGz(raw []byte) (*prepared.Root, error) {
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("open embedded cold baseline gzip: %w", err)
	}
	defer gz.Close()

	fsys := base.NewBlockMemFS()
	if err := fsys.MkdirAll("db/data", 0755); err != nil {
		return nil, err
	}

	tr := tar.NewReader(gz)
	chunk := make([]byte, prepared.BlockSize)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read embedded cold baseline tar: %w", err)
		}
		rel := strings.TrimPrefix(path.Clean(hdr.Name), "/")
		if rel == "" || rel == "." || strings.HasPrefix(rel, "..") {
			continue
		}
		dst := path.Join("db/data", rel)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := fsys.MkdirAll(dst, 0755); err != nil {
				return nil, err
			}
		case tar.TypeReg, tar.TypeRegA:
			if dir := path.Dir(dst); dir != "." {
				if err := fsys.MkdirAll(dir, 0755); err != nil {
					return nil, err
				}
			}
			f, err := fsys.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0600)
			if err != nil {
				return nil, err
			}
			if hdr.Size > 0 {
				if err := f.Truncate(hdr.Size); err != nil {
					_ = f.Close()
					return nil, err
				}
				var off int64
				for off < hdr.Size {
					want := int(min(int64(len(chunk)), hdr.Size-off))
					if _, err := io.ReadFull(tr, chunk[:want]); err != nil {
						_ = f.Close()
						return nil, fmt.Errorf("extract %s: %w", rel, err)
					}
					if !isAllZero(chunk[:want]) {
						if _, err := f.WriteAt(chunk[:want], off); err != nil {
							_ = f.Close()
							return nil, fmt.Errorf("write %s at %d: %w", rel, off, err)
						}
					}
					off += int64(want)
				}
			}
			if err := f.Close(); err != nil {
				return nil, err
			}
		}
	}

	cap := &prepared.Capture{}
	if err := cap.BindRootSource(fsys.RootSource(), GuestSHA256); err != nil {
		return nil, fmt.Errorf("bind embedded cold baseline capture: %w", err)
	}
	cap.Request()
	if err := fsys.FreezeRootAt("db/data", GuestSHA256, cap); err != nil {
		return nil, fmt.Errorf("freeze embedded cold baseline: %w", err)
	}
	return cap.TakeRoot(GuestSHA256)
}
