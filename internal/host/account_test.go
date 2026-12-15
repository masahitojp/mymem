package host

import (
	"strings"
	"testing"
)

func TestAccountValidation(t *testing.T) {
	good := Account{User: strings.Repeat("u", 32), Password: strings.Repeat(" ", 128), Database: strings.Repeat("d", 64)}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"", "Root", "app:name", "user@host", "app'", "a\n", good.User + "x"} {
		a := good
		a.User = u
		if a.Validate() == nil {
			t.Errorf("accepted user %q", u)
		}
	}
	for _, d := range []string{"", "a%b", "a.b", "SYS", "MySQL", "Information_Schema", "performance_schema", "bad`", good.Database + "x"} {
		a := good
		a.Database = d
		if a.Validate() == nil {
			t.Errorf("accepted database %q", d)
		}
	}
	for _, p := range []string{"", "\n", "\x00", "\x7f", "é", good.Password + "x"} {
		a := good
		a.Password = p
		if a.Validate() == nil {
			t.Error("accepted invalid password")
		}
	}
}
