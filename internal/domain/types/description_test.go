package types_test

import (
	"degops-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDescription_ItShouldCreateAResource(t *testing.T) {
	validDescription := "This is a valid description"

	sut, err := types.NewDescription(validDescription)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Description{}, sut)
}

func TestDescription_ItShouldResultAnErrorForAnInvalidDescription(t *testing.T) {
	invalidDescription := "a"

	sut, err := types.NewDescription(invalidDescription)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidDescription, err)
	assert.Zero(t, sut)
}

func TestDescription_ItShouldResultAnErrorForAnEmptyDescription(t *testing.T) {
	emptyDescription := ""

	sut, err := types.NewDescription(emptyDescription)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidDescription, err)
	assert.Zero(t, sut)
}
