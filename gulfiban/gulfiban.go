// Package gulfiban validates IBANs for Saudi Arabia, UAE, Kuwait, Bahrain,
// Qatar, Oman and Jordan.
//
// Source: SWIFT IBAN Registry release 101,
// https://www.swift.com/sites/default/files/files/iban-registry-v101.pdf
// (country lengths and BBAN structure; Oman is listed there with the example
// OM810180000001299123456), cross-checked against
// https://github.com/arthurdejong/python-stdnum/blob/master/stdnum/iban.dat
// and ISO 13616 (mod-97-10 check, ISO 7064). Registry structures used: SA 24
// (2n 18c), AE 23 (3n 16n), KW 30 (4a 22c), BH 22 (4a 14c), QA 29 (4a 21c),
// OM 23 (3n 16c), JO 30 (4a 4n 18c). Only the country length, character
// classes and the mod-97 check are verified; bank codes are not looked up.
// Compact upper-cases the input.
//
// Format returns the grouped form for a valid IBAN and the compact form
// otherwise.
package gulfiban

import (
	"fmt"
	"sort"
	"strings"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/internal/digits"
)

type spec struct {
	length int
	bban   string
}

var specs = map[string]spec{
	"SA": {24, "nn" + strings.Repeat("c", 18)},
	"AE": {23, strings.Repeat("n", 19)},
	"KW": {30, "aaaa" + strings.Repeat("c", 22)},
	"BH": {22, "aaaa" + strings.Repeat("c", 14)},
	"QA": {29, "aaaa" + strings.Repeat("c", 21)},
	"OM": {23, "nnn" + strings.Repeat("c", 16)},
	"JO": {30, "aaaa" + "nnnn" + strings.Repeat("c", 18)},
}

// Countries returns the supported country codes in sorted order.
func Countries() []string {
	out := make([]string, 0, len(specs))
	for k := range specs {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Compact strips spaces, dashes and bidi marks, maps Arabic-Indic and Persian digits to ASCII and upper-cases. It does not validate.
func Compact(number string) string { return strings.ToUpper(digits.Compact(number)) }

// Validate returns the compact form or an error wrapping a stdnum sentinel error.
func Validate(number string) (string, error) {
	c := Compact(number)
	if len(c) < 2 || !isLetter(c[0]) || !isLetter(c[1]) {
		return "", fmt.Errorf("%w: IBAN must start with a two-letter country code", stdnum.ErrInvalidFormat)
	}
	cc := c[:2]
	sp, ok := specs[cc]
	if !ok {
		return "", fmt.Errorf("%w: country %s is not supported, expected one of %v", stdnum.ErrInvalidFormat, cc, Countries())
	}
	if n := digits.Len(c); n != sp.length {
		return "", fmt.Errorf("%w: IBAN for %s must have %d characters, got %d", stdnum.ErrInvalidLength, cc, sp.length, n)
	}
	if !isDigit(c[2]) || !isDigit(c[3]) {
		return "", fmt.Errorf("%w: IBAN check digits must be numeric", stdnum.ErrInvalidFormat)
	}
	bban := c[4:]
	for i := 0; i < len(sp.bban); i++ {
		ch := bban[i]
		var ok bool
		var want string
		switch sp.bban[i] {
		case 'n':
			ok, want = isDigit(ch), "a digit"
		case 'a':
			ok, want = isUpper(ch), "an upper-case letter"
		default:
			ok, want = isDigit(ch) || isUpper(ch), "a digit or upper-case letter"
		}
		if !ok {
			return "", fmt.Errorf("%w: IBAN character %d must be %s", stdnum.ErrInvalidFormat, i+5, want)
		}
	}
	if mod97(c) != 1 {
		return "", fmt.Errorf("%w: IBAN check digits do not match", stdnum.ErrInvalidChecksum)
	}
	return c, nil
}

// IsValid reports whether number passes Validate.
func IsValid(number string) bool {
	_, err := Validate(number)
	return err == nil
}

// Format returns the IBAN in groups of four for a valid number and the compact form otherwise.
func Format(number string) string {
	c, err := Validate(number)
	if err != nil {
		return Compact(number)
	}
	var b strings.Builder
	for i := 0; i < len(c); i += 4 {
		if i > 0 {
			b.WriteByte(' ')
		}
		end := i + 4
		if end > len(c) {
			end = len(c)
		}
		b.WriteString(c[i:end])
	}
	return b.String()
}

func isDigit(b byte) bool  { return b >= '0' && b <= '9' }
func isUpper(b byte) bool  { return b >= 'A' && b <= 'Z' }
func isLetter(b byte) bool { return isUpper(b) || (b >= 'a' && b <= 'z') }

func mod97(iban string) int {
	r := iban[4:] + iban[:4]
	rem := 0
	for i := 0; i < len(r); i++ {
		ch := r[i]
		if isDigit(ch) {
			rem = (rem*10 + int(ch-'0')) % 97
		} else {
			rem = (rem*100 + int(ch-'A') + 10) % 97
		}
	}
	return rem
}
