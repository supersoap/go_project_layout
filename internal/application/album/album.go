package application

import (
	"context"

	"go_project_layout/internal/domain/service"
	"go_project_layout/internal/model"
)

type AlbumApplication struct {
	albumService *service.AlbumService
}

func NewAlbumApplication(albumService *service.AlbumService) *AlbumApplication {
	return &AlbumApplication{albumService: albumService}
}

func (app *AlbumApplication) GetAlbumsWithPagination(ctx context.Context, page, limit int) ([]model.Album, int64, error) {
	return app.albumService.GetAlbumsWithPagination(ctx, page, limit)
}
