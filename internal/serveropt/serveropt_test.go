package serveropt

import (
	"maps"
	"strings"
	"testing"
)

func TestNormalizeAndRenderMyCnf(t *testing.T) {
	const defaultMyCnf = "[server]\ninnodb-buffer-pool-load-at-startup=OFF\n[embedded]\ninnodb-buffer-pool-load-at-startup=OFF\n"

	t.Run("nil_and_empty_match_default", func(t *testing.T) {
		for _, in := range []map[string]string{nil, {}} {
			norm, err := Normalize(in)
			if err != nil {
				t.Fatalf("Normalize(%v) err = %v", in, err)
			}
			if norm != nil {
				t.Fatalf("Normalize(%v) = %v, want nil", in, norm)
			}
			if got := string(RenderMyCnf(norm)); got != defaultMyCnf {
				t.Fatalf("RenderMyCnf(%v) = %q, want %q", in, got, defaultMyCnf)
			}
		}
	})

	t.Run("local_infile_valid", func(t *testing.T) {
		cases := []struct {
			key  string
			val  string
			want string
		}{
			{"local_infile", "OFF", "OFF"},
			{"local_infile", "off", "OFF"},
			{"local-infile", "Off", "OFF"},
			{"LOCAL_INFILE", "on", "ON"},
			{"Local-Infile", "ON", "ON"},
		}
		for _, tc := range cases {
			in := map[string]string{tc.key: tc.val}
			norm, err := Normalize(in)
			if err != nil {
				t.Fatalf("Normalize(%v) err = %v", in, err)
			}
			if norm[KeyLocalInfile] != tc.want {
				t.Fatalf("Normalize(%v) = %v, want %q", in, norm, tc.want)
			}
			// Mutating caller map must not affect normalized output.
			in[tc.key] = "mutated"
			if norm[KeyLocalInfile] != tc.want {
				t.Fatalf("normalized map mutated via caller map")
			}
			cnf := string(RenderMyCnf(norm))
			wantCnf := "[server]\ninnodb-buffer-pool-load-at-startup=OFF\nlocal-infile=" + tc.want + "\n" +
				"[embedded]\ninnodb-buffer-pool-load-at-startup=OFF\nlocal-infile=" + tc.want + "\n"
			if cnf != wantCnf {
				t.Fatalf("RenderMyCnf = %q, want %q", cnf, wantCnf)
			}
		}
	})

	t.Run("rejects_invalid", func(t *testing.T) {
		cases := []struct {
			name string
			in   map[string]string
			sub  string
		}{
			{"unknown_key", map[string]string{"unknown_option": "100"}, "unsupported"},
			{"duplicate_normalized_key", map[string]string{"local_infile": "ON", "local-infile": "OFF"}, "duplicate"},
			{"bad_value", map[string]string{"local_infile": "0"}, "ON or OFF"},
			{"empty_value", map[string]string{"local_infile": ""}, "ON or OFF"},
			{"value_with_newline", map[string]string{"local_infile": "OFF\n[mysqld]"}, "ON or OFF"},
			{"key_with_space", map[string]string{" local_infile": "OFF"}, "invalid"},
			{"key_with_newline", map[string]string{"local_infile\n": "OFF"}, "invalid"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := Normalize(tc.in); err == nil || !strings.Contains(err.Error(), tc.sub) {
					t.Fatalf("Normalize(%v) err = %v, want substring %q", tc.in, err, tc.sub)
				}
			})
		}
	})

	t.Run("clone_defensive", func(t *testing.T) {
		if Clone(nil) != nil || Clone(map[string]string{}) != nil {
			t.Fatalf("Clone empty should return nil")
		}
		orig := map[string]string{KeyLocalInfile: "OFF"}
		cp := Clone(orig)
		if !maps.Equal(orig, cp) {
			t.Fatalf("Clone mismatch: %v vs %v", orig, cp)
		}
		orig[KeyLocalInfile] = "ON"
		if cp[KeyLocalInfile] != "OFF" {
			t.Fatalf("Clone aliased original map")
		}
	})
}

func TestLocalInfile(t *testing.T) {
	for _, value := range []string{"ON", "OFF"} {
		opts, err := Normalize(map[string]string{
			"LOCAL-INFILE":    strings.ToLower(value),
			KeyMaxConnections: "4",
		})
		if err != nil || opts[KeyLocalInfile] != value || opts[KeyMaxConnections] != "4" {
			t.Fatalf("unexpected options: %v, %v", opts, err)
		}
	}
	for _, value := range []string{"", "0", "1", "yes", " ON", "OFF ", "ON\n", "O\x00N"} {
		if _, err := Normalize(map[string]string{KeyLocalInfile: value}); err == nil {
			t.Errorf("accepted local_infile=%q", value)
		}
	}
	if _, err := Normalize(map[string]string{"local_infile": "ON", "local-infile": "OFF"}); err == nil {
		t.Error("accepted duplicate local_infile")
	}
}

func TestMaxConnections(t *testing.T) {
	for _, v := range []string{"1", "2", "4", "32", "151"} {
		got, err := Normalize(map[string]string{"MAX-CONNECTIONS": v})
		if err != nil || got["max_connections"] != v || strings.Count(string(RenderMyCnf(got)), "max-connections="+v+"\n") != 2 {
			t.Errorf("value %q: %v, %v", v, got, err)
		}
	}
	for _, v := range []string{"", "0", "-1", "+1", "01", " 1", "1 ", "1\n", "1.0", "152", "300", "9999999999999999999999999"} {
		if _, err := Normalize(map[string]string{"max_connections": v}); err == nil || !strings.Contains(err.Error(), "1 to 151") {
			t.Errorf("value %q: %v", v, err)
		}
	}
	if _, err := Normalize(map[string]string{"max_connections": "2", "MAX-CONNECTIONS": "1"}); err == nil {
		t.Error("accepted duplicate limit")
	}
}
