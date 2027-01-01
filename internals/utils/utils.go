package utils

import (
	"errors"
	"strconv"
	"strings"
)

func ToPaise(amount string) (int64, error) {
	amount = strings.ReplaceAll(amount, ",", "")

	whole, fraction, _ := strings.Cut(amount, ".")

	if fraction == "" {
		fraction = "00"
	}

	if len(fraction) == 1 {
		fraction += "0"
	}

	if len(fraction) != 2 || !isDigits(fraction) || !isDigits(whole) {
		return 0, errors.New("invalid transaction amount")
	}
	return strconv.ParseInt(whole+fraction, 10, 64)

}

func isDigits(value string) bool {
	if value == "" {
		return false
	}

	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	return true
}
