// Package stdnum holds the sentinel errors shared by every identifier package
// of stdnum-gulf-go. Use errors.Is to classify a validation failure.
package stdnum

import "errors"

var (
	ErrInvalidLength   = errors.New("invalid length")
	ErrInvalidFormat   = errors.New("invalid format")
	ErrInvalidChecksum = errors.New("invalid checksum")
)
