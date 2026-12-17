package application

import (
	"degops-svc-golden/internal/domain/contracts"
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/types"
)

type ListByUserUseCase struct {
	repository contracts.Repository
}

func NewListByUserUseCase(repository contracts.Repository) *ListByUserUseCase {
	return &ListByUserUseCase{
		repository: repository,
	}
}

func (c *ListByUserUseCase) Execute(id string) ([]*models.Change, error) {
	validId, err := types.NewId(id)
	if err != nil {
		return nil, err
	}

	return c.repository.ListByUserId(&validId)
}
