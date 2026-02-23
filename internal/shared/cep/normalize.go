package cep

import (
	"errors"
	"regexp"
	"strings"
)

var (
	plainCEPRegex     = regexp.MustCompile(`^\d{8}$`)
	formattedCEPRegex = regexp.MustCompile(`^(\d{2}\.\d{3}-\d{3}|\d{5}-\d{3})$`)

	ErrInvalidCEP = errors.New("CEP inválido: formatos aceitos xxxxxxxx, xx.xxx-xxx ou xxxxx-xxx")
)

func Normalize(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", ErrInvalidCEP
	}

	if !plainCEPRegex.MatchString(trimmed) && !formattedCEPRegex.MatchString(trimmed) {
		return "", ErrInvalidCEP
	}

	normalized := strings.NewReplacer(".", "", "-", "").Replace(trimmed)
	if len(normalized) != 8 || !plainCEPRegex.MatchString(normalized) {
		return "", ErrInvalidCEP
	}

	return normalized, nil
}
