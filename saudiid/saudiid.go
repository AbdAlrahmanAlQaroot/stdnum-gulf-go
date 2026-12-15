// Package saudiid validates Saudi national IDs (starting with 1) and iqamas
// (starting with 2): 10 digits.
//
// Length and leading digit: NPHIES patient profile business rules BV-00797
// (national ID, 10 characters, first character 1) and BV-00798 (iqama, 10
// characters, first character 2), https://portal.nphies.sa/ig (profile
// http://nphies.sa/fhir/ksa/nphies-fs/StructureDefinition/patient).
//
// Checksum: the Luhn algorithm (ISO/IEC 7812-1) over all 10 digits, as
// implemented in community validators such as
// https://github.com/dralshehri/saudi-id-validator. No official source
// documents the checksum; the NPHIES rules above are structure only. It is a
// convention, not a specification. Format returns the compact form because no
// grouping is defined.
package saudiid

import (
	"fmt"
	"strings"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/internal/digits"
)

const length = 10

// Compact strips spaces, dashes and bidi marks and maps Arabic-Indic and Persian digits to ASCII. It does not validate.
func Compact(number string) string { return digits.Compact(number) }

// Validate returns the compact form or an error wrapping a stdnum sentinel error.
func Validate(number string) (string, error) {
	c := Compact(number)
	if err := digits.Length("Saudi ID", c, length); err != nil {
		return "", err
	}
	if err := digits.Require("Saudi ID", c); err != nil {
		return "", err
	}
	if c[0] != '1' && c[0] != '2' {
		return "", fmt.Errorf("%w: Saudi ID must start with 1 or 2", stdnum.ErrInvalidFormat)
	}
	if !digits.LuhnValid(c) {
		return "", fmt.Errorf("%w: Saudi ID check digit does not match", stdnum.ErrInvalidChecksum)
	}
	return c, nil
}

// IsValid reports whether number passes Validate.
func IsValid(number string) bool {
	_, err := Validate(number)
	return err == nil
}

// Format returns the compact form.
func Format(number string) string { return Compact(number) }

// IsIqama reports whether the compacted number starts with 2. It does not validate.
func IsIqama(number string) bool { return strings.HasPrefix(Compact(number), "2") }
