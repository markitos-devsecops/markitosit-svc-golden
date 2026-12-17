package application_test

import (
	"degops-svc-golden/internal/application"
	"degops-svc-golden/internal/domain/types"
	"degops-svc-golden/internal/test"
	"testing"

	"github.com/stretchr/testify/assert"
)

var listByUserRepository = test.NewRepositoryStubSpy()
var getListByUserSut = application.NewListByUserUseCase(listByUserRepository)

func TestListByUser_ItShouldResultAResource(t *testing.T) {
	result, err := getListByUserSut.Execute(test.VALID_USER_ID)

	assert.NoError(t, err)
	assert.Equal(t, 1, len(result))
	assert.True(t, listByUserRepository.ListHaveBeenCalled())
}

func TestListByUser_ItShouldResultAnErrorOnInvalidUserId(t *testing.T) {
	_, err := getListByUserSut.Execute(test.NOT_VALID_USER_ID)

	assert.ErrorIs(t, err, types.ErrInvalidId)
	assert.False(t, listByUserRepository.ListHaveBeenCalled())
}
