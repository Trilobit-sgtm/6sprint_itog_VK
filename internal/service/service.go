package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("input data is empty")

// Convert auto-detects the input format and converts:
// text -> morse, morse -> text.
func Convert(data string) (string, error) {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return "", ErrEmptyInput
	}

	if isMorse(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}

func isMorse(data string) bool {
	hasSignal := strings.ContainsFunc(data, func(r rune) bool {
		return r == '.' || r == '-'
	})
	if !hasSignal {
		return false
	}

	hasInvalid := strings.ContainsFunc(data, func(r rune) bool {
		switch r {
		case '.', '-', ' ', '\n', '\r', '\t':
			return false
		default:
			return true
		}
	})

	return !hasInvalid
}
