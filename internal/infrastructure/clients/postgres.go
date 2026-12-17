package clients

import (
	"context"
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/persistence"
	"degops-svc-golden/internal/domain/types"
	"errors"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var _ persistence.Repository = (*PostgresRepository)(nil)

var (
	ErrDSNRequired    = errors.New("dsn is required")
	ErrIdRequired     = errors.New("id is required")
	ErrModelRequired  = errors.New("model is required")
	ErrRecordNotFound = errors.New("record not found")
	ErrNoRowsAffected = errors.New("no rows affected")
)

type PostgresRepository struct {
	db *gorm.DB
}

type changeEntity struct {
	ID          string    `gorm:"column:id;primaryKey;type:uuid"`
	UserID      string    `gorm:"column:user_id;not null;index"`
	Name        string    `gorm:"column:name;not null"`
	Description string    `gorm:"column:description;not null"`
	Tags        string    `gorm:"column:tags;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null"`
}

func (changeEntity) TableName() string {
	return "changes"
}

func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, ErrDSNRequired
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&changeEntity{}); err != nil {
		return nil, err
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}

	return sqlDB.PingContext(ctx)
}

func (r *PostgresRepository) Save(model *models.Change) error {
	entity, err := newChangeEntity(model)
	if err != nil {
		return err
	}

	return r.db.Create(entity).Error
}

func (r *PostgresRepository) Update(model *models.Change) error {
	entity, err := newChangeEntity(model)
	if err != nil {
		return err
	}

	result := r.db.Model(&changeEntity{}).
		Where("id = ?", entity.ID).
		Updates(map[string]any{
			"name":        entity.Name,
			"description": entity.Description,
			"tags":        entity.Tags,
			"updated_at":  entity.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrRecordNotFound
		}
		return ErrNoRowsAffected
	}

	return nil
}

func (r *PostgresRepository) Get(id *types.Id) (*models.Change, error) {
	if id == nil {
		return nil, ErrIdRequired
	}

	var entity changeEntity
	if err := r.db.Where("id = ?", id.Value()).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}

		return nil, ErrNoRowsAffected
	}

	return entity.toDomain()
}

func (r *PostgresRepository) Delete(id *types.Id) error {
	if id == nil {
		return ErrIdRequired
	}

	result := r.db.Where("id = ?", id.Value()).Delete(&changeEntity{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrRecordNotFound
		}
		return ErrNoRowsAffected
	}

	return nil
}

func (r *PostgresRepository) ListByUserId(userId *types.Id) ([]*models.Change, error) {
	if userId == nil {
		return nil, ErrIdRequired
	}

	var entities []changeEntity
	if err := r.db.Where("user_id = ?", userId.Value()).Order("created_at DESC").Find(&entities).Error; err != nil {
		return nil, err
	}

	result := make([]*models.Change, 0, len(entities))
	for _, entity := range entities {
		model, err := entity.toDomain()
		if err != nil {
			return nil, err
		}
		result = append(result, model)
	}

	return result, nil
}

func newChangeEntity(model *models.Change) (*changeEntity, error) {
	if model == nil {
		return nil, ErrModelRequired
	}

	return &changeEntity{
		ID:          model.Id.Value(),
		UserID:      model.UserId.Value(),
		Name:        model.Name.Value(),
		Description: model.Description.Value(),
		Tags:        model.Tags.String(),
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}, nil
}

func (e changeEntity) toDomain() (*models.Change, error) {
	model, errs := models.NewExistingChange(
		e.ID,
		e.UserID,
		e.Name,
		e.Description,
		e.Tags,
		e.CreatedAt,
		e.UpdatedAt,
	)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return model, nil
}
