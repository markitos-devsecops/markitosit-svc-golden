package persistence

import (
	"context"
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/types"
)

type Repository interface {
	Ping(ctx context.Context) error
	Save(model *models.Change) error
	Update(model *models.Change) error
	Get(id *types.Id) (*models.Change, error)
	Delete(id *types.Id) error
	ListByUserId(userId *types.Id) ([]*models.Change, error)
}
