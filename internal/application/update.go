package application

import (
	"degops-svc-golden/internal/domain/persistence"
	"degops-svc-golden/internal/domain/types"
	"errors"
	"time"
)

type UpdateUseCase struct {
	repository persistence.Repository
}

func NewUpdateUseCase(repository persistence.Repository) *UpdateUseCase {
	return &UpdateUseCase{
		repository: repository,
	}
}

func (c *UpdateUseCase) Execute(id, slug, description, tags string) error {
	validId, err := types.NewId(id)
	if err != nil {
		return err
	}
	resource, err := c.repository.Get(&validId)
	if err != nil {
		return err
	}

	var errs []error
	validSlug, err := types.NewSlug(slug)
	if err != nil {
		errs = append(errs, err)
	}

	validDescription, err := types.NewDescription(description)
	if err != nil {
		errs = append(errs, err)
	}

	validTags, err := types.NewTags(tags)
	if err != nil {
		errs = append(errs, err)
	}

	resource.UpdatedAt = time.Now()
	resource.Name = validSlug
	resource.Description = validDescription
	resource.Tags = validTags

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	if err := c.repository.Update(resource); err != nil {
		return err
	}

	return nil
}
