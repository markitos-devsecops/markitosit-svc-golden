package application_test

import (
	"degops-svc-golden/internal/application"
	"degops-svc-golden/internal/domain/types"
	"degops-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var updateRepository = test.NewRepositoryStubSpy()
var updateSut = application.NewUpdateUseCase(updateRepository)

func TestUpdate_ItShouldUpdateAResource(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.VALID_SLUG, test.VALID_DESCRIPTION, test.VALID_TAGS)

	assert.NoError(t, err)
	assert.True(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidName(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.NOT_VALID_SLUG, test.VALID_DESCRIPTION, test.VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidSlug)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())

}

func TestUpdate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.VALID_SLUG, test.NOT_VALID_DESCRIPTION, test.VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidDescription)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.VALID_SLUG, test.VALID_DESCRIPTION, test.NOT_VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}

func TestUpdate_ItShouldResultAnErrorOnInvalidTagsAndSlug(t *testing.T) {
	err := updateSut.Execute(test.VALID_ID, test.NOT_VALID_SLUG, test.VALID_DESCRIPTION, test.NOT_VALID_TAGS)

	assert.ErrorIs(t, err, types.ErrInvalidSlug)
	assert.ErrorIs(t, err, types.ErrInvalidTags)
	assert.False(t, updateRepository.UpdateHaveBeenCalled())
}
