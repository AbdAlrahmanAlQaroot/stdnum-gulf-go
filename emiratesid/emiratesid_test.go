package emiratesid

import (
	"errors"
	"testing"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
)

func TestValid(t *testing.T) {
	tests := []struct{ in, want string }{
		{"784199012345676", "784199012345676"},
		{"784-2000-1234567-2", "784200012345672"},
		{"٧٨٤-١٩٩٠-١٢٣٤٥٦٧-٦", "784199012345676"},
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

func TestFormat(t *testing.T) {
	if got := Format("784199012345676"); got != "784-1990-1234567-6" {
		t.Errorf("Format = %q", got)
	}
	if got := Format("78419901234567A"); got != "78419901234567A" {
		t.Errorf("Format of invalid input = %q", got)
	}
}

func TestInvalid(t *testing.T) {
	tests := []struct {
		in  string
		err error
	}{
		{"784199012345677", stdnum.ErrInvalidChecksum},
		{"78419901234567", stdnum.ErrInvalidLength},
		{"785199012345675", stdnum.ErrInvalidFormat},
		{"78419901234567A", stdnum.ErrInvalidFormat},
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

func FuzzCompactIsValid(f *testing.F) {
	for _, s := range []string{"", "784199012345676", "٧٨٤-١٩٩٠-١٢٣٤٥٦٧-٦", "\xff\xfe"} {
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
