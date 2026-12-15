package gulfiban

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
)

var samples = map[string]string{
	"SA": "SA03 8000 0000 6080 1016 7519",
	"AE": "AE07 0331 2345 6789 0123 456",
	"KW": "KW81 CBKU 0000 0000 0000 1234 5601 01",
	"BH": "BH67 BMAG 0000 1299 1234 56",
	"QA": "QA58 DOHB 0000 1234 5678 90AB CDEF G",
	"OM": "OM81 0180 0000 0129 9123 456",
	"JO": "JO94 CBJO 0010 0000 0000 0131 0003 02",
}

func TestRegistryExamplesAreValid(t *testing.T) {
	var keys []string
	for k := range samples {
		keys = append(keys, k)
	}
	got := Countries()
	if len(got) != len(keys) {
		t.Fatalf("Countries() = %v", got)
	}
	for _, k := range got {
		if _, ok := samples[k]; !ok {
			t.Errorf("unexpected country %s", k)
		}
	}
	for cc, iban := range samples {
		if !IsValid(iban) {
			t.Errorf("%s: IsValid(%q) = false", cc, iban)
		}
		if f := Format(strings.ToLower(strings.ReplaceAll(iban, " ", ""))); f != iban {
			t.Errorf("%s: Format = %q; want %q", cc, f, iban)
		}
	}
	if !reflect.DeepEqual(got, []string{"AE", "BH", "JO", "KW", "OM", "QA", "SA"}) {
		t.Errorf("Countries() not sorted: %v", got)
	}
}

func TestArabicDigits(t *testing.T) {
	got, err := Validate("SA٠٣ ٨٠٠٠ ٠٠٠٠ ٦٠٨٠ ١٠١٦ ٧٥١٩")
	if err != nil || got != "SA0380000000608010167519" {
		t.Errorf("Validate = %q, %v", got, err)
	}
}

func TestInvalid(t *testing.T) {
	tests := []struct {
		in  string
		err error
	}{
		{"SA04 8000 0000 6080 1016 7519", stdnum.ErrInvalidChecksum},
		{"JO94 CBJO 0010 0000 0000 0131 0003 03", stdnum.ErrInvalidChecksum},
		{"SA03 8000 0000 6080 1016 751", stdnum.ErrInvalidLength},
		{"AE07 0331 2345 6789 0123 4567", stdnum.ErrInvalidLength},
		{"DE89 3704 0044 0532 0130 00", stdnum.ErrInvalidFormat},
		{"12345", stdnum.ErrInvalidFormat},
		{"", stdnum.ErrInvalidFormat},
		{"AE07 0331 2345 6789 0123 45A", stdnum.ErrInvalidFormat},
		{"KW81 1BKU 0000 0000 0000 1234 5601 01", stdnum.ErrInvalidFormat},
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

func TestFormatInvalidReturnsCompact(t *testing.T) {
	if got := Format("sa04 8000"); got != "SA048000" {
		t.Errorf("Format = %q", got)
	}
}

func FuzzCompactIsValid(f *testing.F) {
	for _, s := range samples {
		f.Add(s)
	}
	f.Add("")
	f.Add("SA٠٣ ٨٠٠٠")
	f.Add("\xff\xfe")
	f.Fuzz(func(t *testing.T, s string) {
		c := Compact(s)
		if Compact(c) != c {
			t.Errorf("Compact not idempotent for %q", s)
		}
		IsValid(s)
		Format(s)
	})
}
