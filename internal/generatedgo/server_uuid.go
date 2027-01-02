package generatedgo

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
)

const autoCNF = "db/data/auto.cnf"

// Only replace the single setting written by our pinned mysqld. Fail closed
// if a future baseline contains additional options we would otherwise lose.
var serverUUIDFile = regexp.MustCompile(`^\[auto\]\nserver-uuid=[[:xdigit:]]{8}(-[[:xdigit:]]{4}){3}-[[:xdigit:]]{12}\n$`)

// installServerUUID runs on the private mount before mysqld starts. Guest
// UUID generation can collide when several forks start at the same time.
func installServerUUID(fsys *base.BlockMemFS) (string, error) {
	f, err := fsys.OpenFile(autoCNF, os.O_RDONLY, 0)
	if err == nil {
		data, readErr := io.ReadAll(io.LimitReader(f, 57)) // 56 bytes plus one to detect trailing data
		if err := errors.Join(readErr, f.Close()); err != nil {
			return "", err
		}
		if !serverUUIDFile.Match(data) {
			return "", errors.New("unexpected auto.cnf format")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	var id [16]byte
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40 // UUID version 4
	id[8] = id[8]&0x3f | 0x80 // RFC 9562 variant
	uuid := fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
	if err := fsys.WriteFile(autoCNF, []byte("[auto]\nserver-uuid="+uuid+"\n"), 0600); err != nil {
		return "", err
	}
	return uuid, nil
}
