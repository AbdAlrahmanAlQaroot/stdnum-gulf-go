// Package uaetrn validates UAE Tax Registration Numbers (TRN): 15 digits.
//
// Source: UAE Federal Tax Authority e-invoicing page, which describes the TRN
// as 15 digits and the TIN as its first 10 digits,
// https://tax.gov.ae/en/content/uae.einvoicing.aspx. The FTA publishes no
// check-digit algorithm, so this is a format and length check only. TRNs are
// commonly seen starting with 100, but no FTA document states that prefix, so
// it is not enforced. Format returns the compact form because the FTA defines
// no grouping.
package uaetrn

import "github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/internal/digits"

const length = 15

// Compact strips spaces, dashes and bidi marks and maps Arabic-Indic and Persian digits to ASCII. It does not validate.
func Compact(number string) string { return digits.Compact(number) }

// Validate returns the compact form or an error wrapping a stdnum sentinel error.
func Validate(number string) (string, error) {
	c := Compact(number)
	if err := digits.Length("UAE TRN", c, length); err != nil {
		return "", err
	}
	if err := digits.Require("UAE TRN", c); err != nil {
		return "", err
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
