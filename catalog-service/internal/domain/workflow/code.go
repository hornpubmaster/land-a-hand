package workflow

import (
	"errors"
	"regexp"
)

var (
	minCodeLength = 1
	maxCodeLength = 12
)

var (
	ErrCodeTooShort         = errors.New("id is too short")
	ErrCodeTooLong          = errors.New("id is too long")
	ErrCodeInvalidCharacter = errors.New("invalid character")
)

type Code string

func NewCode(code string) (Code, error) {
	if err := validateCode(code); err != nil {
		return "", err
	}
	return Code(code), nil
}

func validateCode(id string) error {
	l := len(id)
	if l < minCodeLength {
		return ErrCodeTooShort
	}
	if l > maxCodeLength {
		return ErrCodeTooLong
	}
	m, err := regexp.MatchString(`^[\w\s]+$`, id)
	if !m || err != nil {
		return ErrCodeInvalidCharacter
	}
	return nil
}
