package application_test

import (
	"degops-svc-golden/internal/application"
	"degops-svc-golden/internal/domain/types"
	"degops-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var getRepository = test.NewRepositoryStubSpy()
var getSut = application.NewGetUseCase(getRepository)

func TestGet_ItShouldResultAResource(t *testing.T) {
	_, err := getSut.Execute(test.VALID_ID)

	assert.NoError(t, err)
	assert.True(t, getRepository.GetHaveBeenCalled())
}

func TestGet_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	_, err := getSut.Execute(test.NOT_VALID_ID)

	assert.ErrorIs(t, err, types.ErrInvalidId)
	assert.False(t, getRepository.GetHaveBeenCalled())
}
