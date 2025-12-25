package mysql

import (
	"context"

	"go_project_layout/internal/model"
	"go_project_layout/internal/repository"

	"gorm.io/gorm"
)

type AlbumRepository struct {
	db *gorm.DB
}

func NewAlbumRepository(db *gorm.DB) repository.AlbumRepository {
	return &AlbumRepository{db: db}
}

func (r *AlbumRepository) GetAlbums(ctx context.Context) ([]model.Album, error) {
	var albums []model.Album
	if err := r.db.WithContext(ctx).Find(&albums).Error; err != nil {
		return nil, err
	}
	return albums, nil
}

func (r *AlbumRepository) GetAlbumsWithPagination(ctx context.Context, page, limit int) ([]model.Album, int64, error) {
	var albums []model.Album
	var total int64

	// Use context for cancellation/timeout support
	db := r.db.WithContext(ctx)

	// Count total records
	if err := db.Model(&model.Album{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Get paginated records
	if err := db.Select("id", "title", "artist", "price").
		Offset(offset).
		Limit(limit).
		Find(&albums).Error; err != nil {
		return nil, 0, err
	}

	return albums, total, nil
}
