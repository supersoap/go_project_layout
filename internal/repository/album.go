package repository

import (
	"context"

	"go_project_layout/internal/model"
)

type AlbumRepository interface {
	GetAlbums(ctx context.Context) ([]model.Album, error)
	GetAlbumsWithPagination(ctx context.Context, page, limit int) ([]model.Album, int64, error)
}
