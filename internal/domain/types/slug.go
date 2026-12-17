package types

import (
	"errors"
	"regexp"
)

var ErrInvalidSlug = errors.New("invalid slug. Must be a valid string as slug-formatted")

var validSlugPattern = regexp.MustCompile(`^[A-Za-z](?:[A-Za-z0-9-]*[A-Za-z0-9])?$`)

type Slug struct {
	value string
}

func NewSlug(value string) (Slug, error) {
	if !validSlugPattern.MatchString(value) {
		return Slug{}, ErrInvalidSlug
	}

	return Slug{value: value}, nil
}

func (s Slug) Value() string {
	return s.value
}
