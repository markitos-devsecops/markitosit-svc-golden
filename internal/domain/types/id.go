package types

import (
	"crypto/rand"
	"errors"
	"fmt"
)

var ErrInvalidId = errors.New("invalid ID. Must be a uuid v4 string")

type Id struct {
	value string
}

func NewId(value string) (Id, error) {
	if !IsUUIDV4(value) {
		return Id{}, ErrInvalidId
	}

	return Id{value: value}, nil
}

func NewRandomId() (Id, error) {
	value, err := GenerateUUIDV4()
	if err != nil {
		return Id{}, err
	}

	return NewId(value)
}

func GenerateUUIDV4() (string, error) {
	var uuid [16]byte
	if _, err := rand.Read(uuid[:]); err != nil {
		return "", err
	}

	uuid[6] = (uuid[6] & 0x0f) | 0x40
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16]), nil
}

func IsUUIDV4(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' ||
		value[18] != '-' || value[23] != '-' || value[14] != '4' {
		return false
	}

	for i := 0; i < len(value); i++ {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !((value[i] >= '0' && value[i] <= '9') ||
			(value[i] >= 'a' && value[i] <= 'f') ||
			(value[i] >= 'A' && value[i] <= 'F')) {
			return false
		}
	}

	if value[19] != '8' && value[19] != '9' && value[19] != 'a' &&
		value[19] != 'b' && value[19] != 'A' && value[19] != 'B' {
		return false
	}

	return true
}

func (i Id) Value() string {
	return i.value
}
