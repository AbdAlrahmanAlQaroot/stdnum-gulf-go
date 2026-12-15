// Package saudivat validates Saudi VAT registration numbers: 15 digits, first
// and last digit are 3.
//
// Source: ZATCA Electronic Invoice XML Implementation Standard v1.2, business
// rules BR-KSA-40 (seller) and BR-KSA-44 (buyer): 15 digits, first and last
// digit 3,
// https://zatca.gov.sa/ar/E-Invoicing/SystemsDevelopers/Documents/20220624_ZATCA_Electronic_Invoice_XML_Implementation_Standard_vF.pdf
//
// No public check-digit algorithm exists, so this is a format and length check
// only. Format returns the compact form because ZATCA defines no grouping.
package saudivat

import (
	"fmt"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/internal/digits"
)

const length = 15

// Compact strips spaces, dashes and bidi marks and maps Arabic-Indic and Persian digits to ASCII. It does not validate.
func Compact(number string) string { return digits.Compact(number) }

// Validate returns the compact form or an error wrapping a stdnum sentinel error.
func Validate(number string) (string, error) {
	c := Compact(number)
	if err := digits.Length("Saudi VAT number", c, length); err != nil {
		return "", err
	}
	if err := digits.Require("Saudi VAT number", c); err != nil {
		return "", err
	}
	if c[0] != '3' || c[length-1] != '3' {
		return "", fmt.Errorf("%w: Saudi VAT number must start and end with 3", stdnum.ErrInvalidFormat)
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
