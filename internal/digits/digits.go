package digits

import (
	"fmt"
	"strings"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
)

func Compact(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		switch {
		case isSeparator(r):
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isSeparator(r rune) bool {
	switch r {
	case ' ', '-', ' ', '‎', '‏', '‪', '‫', '‬':
		return true
	}
	return false
}

func Len(s string) int {
	return len([]rune(s))
}

func Length(name string, c string, want int) error {
	if n := Len(c); n != want {
		return fmt.Errorf("%w: %s must have %d digits, got %d", stdnum.ErrInvalidLength, name, want, n)
	}
	return nil
}

func Require(name, value string) error {
	for _, r := range value {
		if r < '0' || r > '9' {
			return fmt.Errorf("%w: %s must contain digits only", stdnum.ErrInvalidFormat, name)
		}
	}
	return nil
}

func LuhnValid(d string) bool {
	sum := 0
	double := false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if double {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		double = !double
	}
	return sum%10 == 0
}
