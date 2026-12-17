package models

import (
	"degops-svc-golden/internal/domain/types"
	"time"
)

type Change struct {
	Id          types.Id
	UserId      types.Id
	Name        types.Slug
	Description types.Description
	Tags        types.Tags
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewExistingChange(id, userId, name, description, tags string, createdAt time.Time, updatedAt time.Time) (*Change, []error) {
	var errs []error
	validId, err := types.NewId(id)
	if err != nil {
		errs = append(errs, err)
	}

	validUserId, err := types.NewId(userId)
	if err != nil {
		errs = append(errs, err)
	}

	validName, err := types.NewSlug(name)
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

	if len(errs) > 0 {
		return nil, errs
	}

	return &Change{
		Id:          validId,
		UserId:      validUserId,
		Name:        validName,
		Description: validDescription,
		Tags:        validTags,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func NewChange(userId, name, description, tags string) (*Change, []error) {
	var errs []error
	validId, err := types.NewRandomId()
	if err != nil {
		errs = append(errs, err)
	}

	validUserId, err := types.NewId(userId)
	if err != nil {
		errs = append(errs, err)
	}

	validName, err := types.NewSlug(name)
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

	if len(errs) > 0 {
		return nil, errs
	}

	return &Change{
		Id:          validId,
		UserId:      validUserId,
		Name:        validName,
		Description: validDescription,
		Tags:        validTags,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}, nil
}
