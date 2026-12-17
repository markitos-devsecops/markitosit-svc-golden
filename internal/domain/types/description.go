package types

import (
	"errors"
	"regexp"
	"unicode/utf8"
)

const (
	minDescriptionLength = 10
	maxDescriptionLength = 250
)

var ErrInvalidDescription = errors.New("invalid description. Must be between 10 and 250 characters, using letters, spaces, numbers, and hyphens only, starting with a letter and ending with a letter or number")

var validDescriptionPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-\s]*[A-Za-z0-9]$`)

type Description struct {
	value string
}

func NewDescription(value string) (Description, error) {
	length := utf8.RuneCountInString(value)
	if length < minDescriptionLength || length > maxDescriptionLength {
		return Description{}, ErrInvalidDescription
	}

	if !validDescriptionPattern.MatchString(value) {
		return Description{}, ErrInvalidDescription
	}

	return Description{value: value}, nil
}

func (d Description) Value() string {
	return d.value
}
