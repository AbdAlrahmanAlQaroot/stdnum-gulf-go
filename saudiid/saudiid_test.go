package saudiid

import (
	"errors"
	"testing"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
)

func TestValid(t *testing.T) {
	tests := []struct{ in, want string }{
		{"1000000008", "1000000008"},
		{"2000000014", "2000000014"},
		{"١٢٣٤٥٦٧٨٩٧", "1234567897"},
		{"12345 67897", "1234567897"},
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

func TestIsIqama(t *testing.T) {
	if !IsIqama("2000000014") {
		t.Error("2000000014 should be iqama")
	}
	if IsIqama("1000000008") {
		t.Error("1000000008 should not be iqama")
	}
}

func TestInvalid(t *testing.T) {
	tests := []struct {
		in  string
		err error
	}{
		{"1000000009", stdnum.ErrInvalidChecksum},
		{"100000008", stdnum.ErrInvalidLength},
		{"10000000080", stdnum.ErrInvalidLength},
		{"3000000004", stdnum.ErrInvalidFormat},
		{"10000000O8", stdnum.ErrInvalidFormat},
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
	if got := Format("100-000-0008"); got != "1000000008" {
		t.Errorf("Format = %q", got)
	}
}

func FuzzCompactIsValid(f *testing.F) {
	for _, s := range []string{"", "1000000008", "١٢٣٤٥٦٧٨٩٧", "\xff\xfe"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		c := Compact(s)
		if Compact(c) != c {
			t.Errorf("Compact not idempotent for %q", s)
		}
		IsValid(s)
		Format(s)
		IsIqama(s)
	})
}
