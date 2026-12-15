package generatedgo

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/host"
)

func TestAccountCollisionAndCancelledLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx := t.Context()
	a := host.Account{User: "app", Password: "sample7", Database: "test"}
	svc, err := StartMySQL84(ctx, nil, time.Second, io.Discard, host.StartOptions{Account: a})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close(ctx)
	s := svc.(*mysql84Service)
	other := a
	other.Password = "unrelated"
	if err = s.prepareAccount(ctx, other, true); err == nil || err.Error() != "application account provisioning failed" {
		t.Fatalf("collision: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err = s.prepareAccount(cancelled, a, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled login: %v", err)
	}
	if err = s.prepareAccount(ctx, a, false); err != nil {
		t.Fatal(err)
	}
}
