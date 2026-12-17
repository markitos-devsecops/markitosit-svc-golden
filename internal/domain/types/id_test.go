package types_test

import (
	"degops-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestId_ItShouldCreateAResource(t *testing.T) {
	validId := "a7ce58dc-dc68-4072-8803-8a3bdf86bf92"

	sut, err := types.NewId(validId)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Id{}, sut)
}

func TestId_ItShouldResultAnErrorForAnInvalidId(t *testing.T) {
	invalidId := "invalid-id"

	sut, err := types.NewId(invalidId)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidId, err)
	assert.Zero(t, sut)
}

func TestId_ItShouldResultAnErrorForAnEmptyId(t *testing.T) {
	emptyId := ""

	sut, err := types.NewId(emptyId)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidId, err)
	assert.Zero(t, sut)
}
