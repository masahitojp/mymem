package host

// Rejected is a typed non-fatal precondition rejection surfaced to public callers.
type Rejected struct {
	Code    string
	Message string
}

func (e *Rejected) Error() string { return e.Message }

// StartOptions configures host startup beyond the core timeouts.
type StartOptions struct {
	TLS           bool
	Account       Account
	SQLMode       *string
	ServerOptions map[string]string
}
