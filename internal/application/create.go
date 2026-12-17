package application

import (
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/persistence"
	"errors"
)

type CreateUseCase struct {
	repository persistence.Repository
}

func NewCreateUseCase(repository persistence.Repository) *CreateUseCase {
	return &CreateUseCase{
		repository: repository,
	}
}

func (c *CreateUseCase) Execute(userId, slug, description, tags string) (*string, error) {
	resource, errs := models.NewChange(userId, slug, description, tags)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	if err := c.repository.Save(resource); err != nil {
		return nil, err
	}

	result := resource.Id.Value()

	return &result, nil
}
