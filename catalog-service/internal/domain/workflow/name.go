package workflow

import (
	"errors"
)

var (
	minNameLength = 2
	maxNameLength = 32
)

var (
	ErrNameTooShort = errors.New("name is too short")
	ErrNameTooLong  = errors.New("name is too long")
)

type Name string

func NewName(name string) (Name, error) {
	if err := validateName(name); err != nil {
		return "", err
	}
	return Name(name), nil
}

func (name Name) String() string {
	return string(name)
}

func validateName(name string) error {
	l := len(name)
	if l < minNameLength {
		return ErrNameTooShort
	}
	if l > maxNameLength {
		return ErrNameTooLong
	}
	return nil
}
