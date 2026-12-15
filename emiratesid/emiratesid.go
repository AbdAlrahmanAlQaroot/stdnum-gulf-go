// Package emiratesid validates UAE Emirates IDs: 784-YYYY-NNNNNNN-C, 15 digits.
//
// Shape: country code 784 (ISO 3166-1 numeric for the UAE,
// https://www.iso.org/obp/ui/#iso:code:3166:AE), a 4-digit year, a 7-digit
// serial and a check digit. Checksum: Luhn (ISO/IEC 7812-1) over all 15 digits.
// The issuer (ICP) publishes neither the layout nor the algorithm; both come
// from community validators, for example
// https://docs.rs/al-imarat-raqm-al-huwiyah/latest/al_imarat_raqm_al_huwiyah/
// , so there is no official source. The year is not range checked.
//
// Format returns the dashed form for a valid number and the compact form
// otherwise.
package emiratesid

import (
	"fmt"
	"strings"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/internal/digits"
)

const length = 15

// Compact strips spaces, dashes and bidi marks and maps Arabic-Indic and Persian digits to ASCII. It does not validate.
func Compact(number string) string { return digits.Compact(number) }

// Validate returns the compact form or an error wrapping a stdnum sentinel error.
func Validate(number string) (string, error) {
	c := Compact(number)
	if err := digits.Length("Emirates ID", c, length); err != nil {
		return "", err
	}
	if err := digits.Require("Emirates ID", c); err != nil {
		return "", err
	}
	if !strings.HasPrefix(c, "784") {
		return "", fmt.Errorf("%w: Emirates ID must start with 784", stdnum.ErrInvalidFormat)
	}
	if !digits.LuhnValid(c) {
		return "", fmt.Errorf("%w: Emirates ID check digit does not match", stdnum.ErrInvalidChecksum)
	}
	return c, nil
}

// IsValid reports whether number passes Validate.
func IsValid(number string) bool {
	_, err := Validate(number)
	return err == nil
}

// Format returns 784-YYYY-NNNNNNN-C for a valid number and the compact form otherwise.
func Format(number string) string {
	c, err := Validate(number)
	if err != nil {
		return Compact(number)
	}
	return c[:3] + "-" + c[3:7] + "-" + c[7:14] + "-" + c[14:]
}
