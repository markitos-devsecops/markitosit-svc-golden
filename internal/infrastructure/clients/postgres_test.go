package clients

import (
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/types"
	"degops-svc-golden/internal/test"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const testPostgresDSN = "postgres://postgres:postgres@localhost:5432/service_changes?sslmode=disable"

func TestPostgresRepositorySave(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestChange(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})

	err := repository.Save(model)

	assert.NoError(t, err)
}

func TestPostgresRepositoryUpdate(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestChange(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})
	assert.NoError(t, repository.Save(model))

	name, err := types.NewSlug("updated-slug")
	assert.NoError(t, err)
	description, err := types.NewDescription("updated-description")
	assert.NoError(t, err)
	tags, err := types.NewTags("updated,tag")
	assert.NoError(t, err)
	model.Name = name
	model.Description = description
	model.Tags = tags
	model.UpdatedAt = time.Now()

	err = repository.Update(model)
	result, getErr := repository.Get(&model.Id)

	assert.NoError(t, err)
	assert.NoError(t, getErr)
	assert.Equal(t, model.Name.Value(), result.Name.Value())
	assert.Equal(t, model.Description.Value(), result.Description.Value())
	assert.Equal(t, model.Tags.String(), result.Tags.String())
}

func TestPostgresRepositoryGet(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestChange(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})
	assert.NoError(t, repository.Save(model))

	result, err := repository.Get(&model.Id)

	assert.NoError(t, err)
	assert.Equal(t, model.Id.Value(), result.Id.Value())
	assert.Equal(t, model.UserId.Value(), result.UserId.Value())
	assert.Equal(t, model.Name.Value(), result.Name.Value())
	assert.Equal(t, model.Description.Value(), result.Description.Value())
	assert.Equal(t, model.Tags.String(), result.Tags.String())
}

func TestPostgresRepositoryDelete(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestChange(t)
	assert.NoError(t, repository.Save(model))

	err := repository.Delete(&model.Id)
	_, getErr := repository.Get(&model.Id)

	assert.NoError(t, err)
	assert.ErrorIs(t, getErr, ErrRecordNotFound)
}

func TestPostgresRepositoryListByUserId(t *testing.T) {
	repository := newTestRepository(t)
	model := newTestChange(t)
	t.Cleanup(func() {
		_ = repository.Delete(&model.Id)
	})
	assert.NoError(t, repository.Save(model))

	result, err := repository.ListByUserId(&model.UserId)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
	assert.Equal(t, model.Id.Value(), result[0].Id.Value())
}

func newTestRepository(t *testing.T) *PostgresRepository {
	t.Helper()

	repository, err := NewPostgresRepository(testPostgresDSN)
	assert.NoError(t, err)

	return repository
}

func newTestChange(t *testing.T) *models.Change {
	t.Helper()

	model, errs := models.NewChange(
		test.VALID_USER_ID,
		test.VALID_SLUG,
		test.VALID_DESCRIPTION,
		test.VALID_TAGS,
	)
	assert.Empty(t, errs)

	return model
}
