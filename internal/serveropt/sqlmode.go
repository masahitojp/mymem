package serveropt

import (
	"errors"
	"fmt"
	"strings"
)

const maxSQLModeBytes = 4096

var forbiddenInputSQLModes = map[string]bool{
	"ANSI_QUOTES":          true,
	"NO_BACKSLASH_ESCAPES": true,
	"ORACLE":               true,
	"EMPTY_STRING_IS_NULL": true,
	"ANSI":                 true,
	"POSTGRESQL":           true,
	"MSSQL":                true,
	"DB2":                  true,
	"MAXDB":                true,
}

// ValidateSQLMode checks the raw startup sql_mode string before launching a guest.
// Empty string clears all modes. Non-empty values must be comma-separated ASCII
// flag identifiers (^[A-Za-z][A-Za-z0-9_]*$ after trimming ASCII space/tab only).
func ValidateSQLMode(raw string) (string, error) {
	if len(raw) > maxSQLModeBytes {
		return "", fmt.Errorf("sql_mode exceeds %d bytes", maxSQLModeBytes)
	}
	if raw == "" {
		return "", nil
	}
	parts := strings.Split(raw, ",")
	tokens := make([]string, 0, len(parts))
	for _, part := range parts {
		tok := strings.Trim(part, " \t")
		if tok == "" {
			return "", errors.New("sql_mode contains an empty flag")
		}
		if !isSQLModeIdentifier(tok) {
			return "", fmt.Errorf("invalid sql_mode flag %q", tok)
		}
		upper := strings.ToUpper(tok)
		if forbiddenInputSQLModes[upper] {
			return "", fmt.Errorf("unsupported sql_mode flag %q", upper)
		}
		tokens = append(tokens, upper)
	}
	return strings.Join(tokens, ","), nil
}

func isSQLModeIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}
	c0 := s[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}
