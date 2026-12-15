package generatedgo

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/host"
)

func TestServerTLSIdentity(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx := t.Context()
	start := func(enabled bool) *mysql84Service {
		t.Helper()
		svc, err := StartMySQL84(ctx, nil, time.Second, io.Discard, host.StartOptions{TLS: enabled})
		if err != nil {
			t.Fatal(err)
		}
		return svc.(*mysql84Service)
	}
	plain := start(false)
	if _, err := plain.fsys.Stat("db/server-key.pem"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected default key status: %v", err)
	}
	if err := plain.Close(ctx); err != nil {
		t.Fatal(err)
	}

	s := start(true)
	defer s.Close(ctx)
	read := func(path string) []byte {
		t.Helper()
		f, err := s.fsys.OpenFile(path, os.O_RDONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	key := read("db/server-key.pem")
	if len(key) == 0 || bytes.Equal(key, read("db/data/server-key.pem")) {
		t.Fatal("expected a fresh private key outside the snapshot datadir")
	}
	// The certificate from the packaged datadir must not authenticate the
	// serving guest. The driver's required TLS mode must not downgrade.
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(read("db/data/server-cert.pem")) {
		t.Fatal("missing baseline certificate")
	}
	db, err := s.openAccountDB(host.Account{}.Connection(), time.Second, 5*time.Second, &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var verification *tls.CertificateVerificationError
	if err := db.PingContext(ctx); !errors.As(err, &verification) {
		t.Fatalf("expected untrusted leaf: %v", err)
	}
}
