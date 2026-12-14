package host

import (
	"errors"
	"regexp"
	"strings"
)

// Account is copied into the owning snapshot. Its zero value disables provisioning.
type Account struct {
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
}

var (
	accountName       = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	printablePassword = regexp.MustCompile(`^[ -~]{1,128}$`)
)

// Validate expects a fully resolved application account, including the database.
func (a Account) Validate() error {
	if len(a.User) > 32 || !accountName.MatchString(a.User) || strings.EqualFold(a.User, "root") {
		return errors.New("invalid or reserved application user")
	}
	if !printablePassword.MatchString(a.Password) {
		return errors.New("application password must contain 1-128 printable ASCII characters")
	}
	if len(a.Database) > 64 || !accountName.MatchString(a.Database) {
		return errors.New("invalid application database")
	}
	switch strings.ToLower(a.Database) {
	case "mysql", "sys", "information_schema", "performance_schema":
		return errors.New("reserved application database")
	}
	return nil
}

// Connection returns the legacy connection settings only when no account was requested.
func (a Account) Connection() Account {
	if a == (Account{}) {
		return Account{User: "root", Database: "test"}
	}
	return a
}
