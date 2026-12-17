package application

import (
	"degops-svc-golden/internal/domain/contracts"
	"degops-svc-golden/internal/domain/types"
)

type DeleteUseCase struct {
	repository contracts.Repository
}

func NewDeleteUseCase(repository contracts.Repository) *DeleteUseCase {
	return &DeleteUseCase{
		repository: repository,
	}
}

func (c *DeleteUseCase) Execute(id string) error {
	validId, err := types.NewId(id)
	if err != nil {
		return err
	}

	return c.repository.Delete(&validId)
}
