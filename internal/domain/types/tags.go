package types

import (
	"errors"
	"regexp"
	"strings"
)

const maxTags = 10

var (
	ErrInvalidTags = errors.New("invalid tags. Must be a valid string as tags-formatted")
	ErrTooManyTags = errors.New("too many tags. Maximum allowed is 10")
)

var singleTagPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{2,19}$`)

type Tags struct {
	value string
}

func NewTags(value string) (Tags, error) {
	if value == "" {
		return Tags{}, ErrInvalidTags
	}

	parts := strings.Split(value, ",")
	if len(parts) > maxTags {
		return Tags{}, ErrTooManyTags
	}

	for _, tag := range parts {
		if !singleTagPattern.MatchString(tag) {
			return Tags{}, ErrInvalidTags
		}
	}

	return Tags{value: value}, nil
}

func (t Tags) String() string {
	return t.value
}
