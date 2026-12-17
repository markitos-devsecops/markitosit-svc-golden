package application_test

import (
	"degops-svc-golden/internal/application"
	"degops-svc-golden/internal/domain/types"
	"degops-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var createRepository = test.NewRepositoryStubSpy()
var createSut = application.NewCreateUseCase(createRepository)

func TestCreate_ItShouldCreateAResource(t *testing.T) {

	result, err := createSut.Execute(test.VALID_USER_ID, test.VALID_SLUG, test.VALID_DESCRIPTION, test.VALID_TAGS)

	assert.NotNil(t, result)
	assert.NoError(t, err)
	assert.True(t, createRepository.SaveHaveBeenCalled())
	assert.True(t, types.IsUUIDV4(*result))
}

func TestCreate_ItShouldResultAnErrorOnInvalidName(t *testing.T) {
	result, err := createSut.Execute(test.VALID_USER_ID, test.NOT_VALID_SLUG, test.VALID_DESCRIPTION, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidSlug)
	assert.False(t, createRepository.SaveHaveBeenCalled())

}

func TestCreate_ItShouldResultAnErrorOnInvalidUserId(t *testing.T) {
	result, err := createSut.Execute(test.NOT_VALID_USER_ID, test.VALID_SLUG, test.VALID_DESCRIPTION, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidId)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	result, err := createSut.Execute(test.NOT_VALID_USER_ID, test.VALID_SLUG, test.NOT_VALID_DESCRIPTION, test.VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidDescription)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	result, err := createSut.Execute(test.NOT_VALID_USER_ID, test.VALID_SLUG, test.VALID_DESCRIPTION, test.NOT_VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTagsAndSlug(t *testing.T) {
	result, err := createSut.Execute(test.VALID_USER_ID, test.NOT_VALID_SLUG, test.VALID_DESCRIPTION, test.NOT_VALID_TAGS)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, types.ErrInvalidSlug)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, createRepository.SaveHaveBeenCalled())
}
