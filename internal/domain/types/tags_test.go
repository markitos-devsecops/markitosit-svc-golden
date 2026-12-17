package types_test

import (
	"degops-svc-golden/internal/domain/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTags_ItShouldCreateAResource(t *testing.T) {
	valid := "tag1,tag2,tag3"

	sut, err := types.NewTags(valid)

	assert.Nil(t, err)
	assert.NotNil(t, sut)
	assert.IsType(t, types.Tags{}, sut)
}

func TestTags_ItShouldResultAnErrorForAnInvalidValue(t *testing.T) {
	invalid := "a"

	sut, err := types.NewTags(invalid)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidTags, err)
	assert.Zero(t, sut)
}

func TestTags_ItShouldResultAnErrorForAnEmptyValue(t *testing.T) {
	empty := ""

	sut, err := types.NewTags(empty)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrInvalidTags, err)
	assert.Zero(t, sut)
}

func TestTags_ItShouldResultAnErrorForTooManyTags(t *testing.T) {
	tooMany := "tag1,tag2,tag3,tag4,tag5,tag6,tag7,tag8,tag9,tag10,tag11"

	sut, err := types.NewTags(tooMany)

	assert.NotNil(t, err)
	assert.Equal(t, types.ErrTooManyTags, err)
	assert.Zero(t, sut)
}
