package uaetrn

import (
	"errors"
	"testing"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
)

func TestValid(t *testing.T) {
	tests := []struct{ in, want string }{
		{"100000000000003", "100000000000003"},
		{"1001 2345 6700 003", "100123456700003"},
		{"١٠٠١٢٣٤٥٦٧٠٠٠٠٣", "100123456700003"},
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
		{"10000000000003", stdnum.ErrInvalidLength},
		{"1000000000000003", stdnum.ErrInvalidLength},
		{"10000000000000X", stdnum.ErrInvalidFormat},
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
	if got := Format("1000 0000 0000 003"); got != "100000000000003" {
		t.Errorf("Format = %q", got)
	}
}

func FuzzCompactIsValid(f *testing.F) {
	for _, s := range []string{"", "100000000000003", "١٠٠١٢٣٤٥٦٧٠٠٠٠٣", "\xff\xfe"} {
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
