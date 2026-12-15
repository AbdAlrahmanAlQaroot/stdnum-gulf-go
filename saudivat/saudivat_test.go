package saudivat

import (
	"errors"
	"testing"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
)

func TestValid(t *testing.T) {
	tests := []struct{ in, want string }{
		{"300000000000003", "300000000000003"},
		{"3101 2239-3500003", "310122393500003"},
		{"٣١٠١٢٢٣٩٣٥٠٠٠٠٣", "310122393500003"},
		{"۳۱۰۱۲۲۳۹۳۵۰۰۰۰۳", "310122393500003"},
	}
	for _, tc := range tests {
		got, err := Validate(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("Validate(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
		if !IsValid(tc.in) {
			t.Errorf("IsValid(%q) = false", tc.in)
		}
	}
}

func TestInvalid(t *testing.T) {
	tests := []struct {
		in  string
		err error
	}{
		{"30000000000003", stdnum.ErrInvalidLength},
		{"300000000000001", stdnum.ErrInvalidFormat},
		{"100000000000003", stdnum.ErrInvalidFormat},
		{"30000000000000A", stdnum.ErrInvalidFormat},
		{"", stdnum.ErrInvalidLength},
	}
	for _, tc := range tests {
		_, err := Validate(tc.in)
		if !errors.Is(err, tc.err) {
			t.Errorf("Validate(%q) error = %v; want %v", tc.in, err, tc.err)
		}
		if IsValid(tc.in) {
			t.Errorf("IsValid(%q) = true", tc.in)
		}
	}
}

func TestFormatIsCompact(t *testing.T) {
	if got := Format("3000-0000-0000-003"); got != "300000000000003" {
		t.Errorf("Format = %q", got)
	}
}

func FuzzCompactIsValid(f *testing.F) {
	for _, s := range []string{"", "300000000000003", "٣١٠١٢٢٣٩٣٥٠٠٠٠٣", "\xff\xfe"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		c := Compact(s)
		if Compact(c) != c {
			t.Errorf("Compact not idempotent for %q", s)
		}
		IsValid(s)
		Format(s)
	})
}
