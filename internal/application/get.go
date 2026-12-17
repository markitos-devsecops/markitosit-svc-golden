package application

import (
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/persistence"
	"degops-svc-golden/internal/domain/types"
)

type GetUseCase struct {
	repository persistence.Repository
}

func NewGetUseCase(repository persistence.Repository) *GetUseCase {
	return &GetUseCase{
		repository: repository,
	}
}

func (c *GetUseCase) Execute(id string) (*models.Change, error) {
	validId, err := types.NewId(id)
	if err != nil {
		return nil, err
	}
	resource, err := c.repository.Get(&validId)
	if err != nil {
		return nil, err
	}

	return resource, nil
}
