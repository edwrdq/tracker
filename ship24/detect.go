package ship24

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var ErrInvalidNumber = errors.New("ship24: invalid tracking number")

func Normalize(number string) string {
	number = strings.TrimSpace(number)
	number = strings.ReplaceAll(number, " ", "")
	number = strings.ReplaceAll(number, "-", "")
	number = strings.ToUpper(number)
	return number
}

func Validate(number string) error {
	if len(number) < 8 {
		return fmt.Errorf("%w: too short", ErrInvalidNumber)
	}
	if len(number) > 40 {
		return fmt.Errorf("%w: too long", ErrInvalidNumber)
	}
	for _, r := range number {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return fmt.Errorf("%w: unexpected character %q", ErrInvalidNumber, r)
		}
	}
	return nil
}
