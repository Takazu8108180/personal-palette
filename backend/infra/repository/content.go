package repository

import (
	"context"
	"errors"

	"github.com/takazu8108180/personal-palette/backend/domain"
	"github.com/takazu8108180/personal-palette/backend/domain/entity"
	"github.com/takazu8108180/personal-palette/backend/domain/repository"
	"github.com/takazu8108180/personal-palette/backend/infra/database"
	"github.com/takazu8108180/personal-palette/backend/infra/repository/dto"
	"gorm.io/gorm"
)

type ContentRepository struct {
	db *database.DB
}

var _ repository.ContentRepository = (*ContentRepository)(nil)

func NewContentRepository(db *database.DB) *ContentRepository {
	return &ContentRepository{
		db: db,
	}
}

func (r *ContentRepository) Create(ctx context.Context, content *entity.Content) error {
	contentDTO := dto.ContentDTO{
		ID:        content.ID(),
		Title:     content.Title(),
		Genre:     content.Genre(),
		Review:    content.Review(),
		Notes:     content.Notes(),
		Tag:       content.Tag(),
		Score:     content.Score(),
		CreatedAt: content.CreatedAt(),
		UpdatedAt: content.UpdatedAt(),
	}

	err := r.db.Conn.WithContext(ctx).Create(&contentDTO).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ContentRepository) List(ctx context.Context) ([]*entity.Content, error) {
	var dtos []dto.ContentDTO
	if err := r.db.Conn.WithContext(ctx).Find(&dtos).Error; err != nil {
		return nil, err
	}

	contents := make([]*entity.Content, 0, len(dtos))
	for _, d := range dtos {
		c := entity.NewContentFromRecord(
			d.ID,
			d.Title,
			d.Genre,
			d.Review,
			d.Notes,
			d.Tag,
			d.Score,
			d.CreatedAt,
			d.UpdatedAt,
		)
		contents = append(contents, c)
	}

	return contents, nil
}

func (r *ContentRepository) GetByID(ctx context.Context, id string) (*entity.Content, error) {
	var dto dto.ContentDTO
	if err := r.db.Conn.WithContext(ctx).First(&dto, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	content := entity.NewContentFromRecord(
		dto.ID,
		dto.Title,
		dto.Genre,
		dto.Review,
		dto.Notes,
		dto.Tag,
		dto.Score,
		dto.CreatedAt,
		dto.UpdatedAt,
	)

	return content, nil
}

func (r *ContentRepository) Update(ctx context.Context, id string, content *entity.Content) (*entity.Content, error) {
	var existing dto.ContentDTO
	if err := r.db.Conn.WithContext(ctx).First(&existing, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	existing.Title = content.Title()
	existing.Genre = content.Genre()
	existing.Review = content.Review()
	existing.Notes = content.Notes()
	existing.Tag = content.Tag()
	existing.Score = content.Score()

	if err := r.db.Conn.WithContext(ctx).Save(&existing).Error; err != nil {
		return nil, err
	}

	updatedContent := entity.NewContentFromRecord(
		existing.ID,
		existing.Title,
		existing.Genre,
		existing.Review,
		existing.Notes,
		existing.Tag,
		existing.Score,
		existing.CreatedAt,
		existing.UpdatedAt,
	)

	return updatedContent, nil
}

func (r *ContentRepository) Delete(ctx context.Context, id string) error {
	result := r.db.Conn.WithContext(ctx).Where("id = ?", id).Delete(&dto.ContentDTO{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
