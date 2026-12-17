package types_test

import (
	"degops-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSlug_ItShouldCreateAResource(t *testing.T) {
	validName := "John-Doe"

	sut, err := types.NewSlug(validName)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Slug{}, sut)
}

func TestSlug_ItShouldResultAnErrorForAnInvalidName(t *testing.T) {
	invalidName := "an invalid name must be slug-formatted"

	sut, err := types.NewSlug(invalidName)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidSlug, err)
	assert.Zero(t, sut)
}

func TestSlug_ItShouldResultAnErrorForAnEmptyName(t *testing.T) {
	emptyName := ""

	sut, err := types.NewSlug(emptyName)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidSlug, err)
	assert.Zero(t, sut)
}
