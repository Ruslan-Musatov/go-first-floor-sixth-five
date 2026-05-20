package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert automatically detects Morse code or plain text and converts it.
func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", errors.New("empty data")
	}

	if strings.ContainsFunc(data, func(r rune) bool {
		return r != '.' && r != '-' && !strings.ContainsRune(" \t\r\n", r)
	}) {
		return morse.ToMorse(data), nil
	}

	return morse.ToText(data), nil
}
