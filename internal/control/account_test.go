package control

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/masahitojp/mymem/internal/diagnostic"
)

func TestAccountRejectedBeforeAdmission(t *testing.T) {
	a := json.RawMessage(`{"user":"app","password":"sample7","database":"test"}`)
	for _, r := range []Request{
		{Op: "start", Account: json.RawMessage("null")},
		{Op: "start", Account: json.RawMessage(`{"user":"root","password":"sample7","database":"test"}`)},
		{Op: "start", Account: json.RawMessage(`{"password":42}`)},
		{Op: "start", InheritedAccount: a},
		{Op: "start", TransferPath: "missing", Account: a},
		{Op: "start", TransferPath: "missing", Account: a, InheritedAccount: a},
		{Op: "fork", Account: a}, {Op: "fork", InheritedAccount: a}, {Op: "live_create", Account: a}, {Op: "live_reset", InheritedAccount: a},
	} {
		res, err := newManager().call(context.Background(), r)
		var d *diagnostic.Error
		if !errors.As(err, &d) || d.Code != "invalid_options" || d.Stage != "account" || strings.Contains(err.Error(), "sample7") || res["closed"] != false {
			t.Fatalf("%s: expected redacted account rejection, got %v", r.Op, err)
		}
	}
}
