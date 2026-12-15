package generatedgo

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/timing"
)

// prepareAccount runs once per new server, before it can become a standby.
// Snapshot files retain grants but not the caching_sha2_password cache.
func (s *mysql84Service) prepareAccount(ctx context.Context, account host.Account, fresh bool) error {
	if fresh {
		if err := s.provisionAccount(ctx, account); err != nil {
			return accountFailure(ctx, "application account provisioning failed")
		}
	}
	db, err := s.openAccountDB(account, 5*time.Second, 10*time.Second, nil)
	if err != nil {
		return accountFailure(ctx, "application connection setup failed")
	}
	pingErr := db.PingContext(ctx)
	if closeErr := db.Close(); pingErr != nil || closeErr != nil {
		return accountFailure(ctx, "application account login failed")
	}
	timing.Mark(ctx, "application_login_complete")
	return ctx.Err()
}

// Never propagate a driver error containing SQL or credentials.
func accountFailure(ctx context.Context, message string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New(message)
}

func (s *mysql84Service) provisionAccount(ctx context.Context, a host.Account) (err error) {
	db, err := s.openInternalDB(5*time.Second, 10*time.Second)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	// Validate limits names to letters, digits, '_' and '-'. GRANT treats
	// underscores as wildcards even inside a quoted database identifier.
	schema := "`" + a.Database + "`"
	pattern := strings.ReplaceAll(schema, "_", `\_`)
	principal := "'" + a.User + "'@'127.0.0.1'"
	if _, err = db.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS "+schema); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "CREATE USER "+principal+" IDENTIFIED BY ?", a.Password); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "GRANT ALL ON "+pattern+".* TO "+principal)
	return err
}
