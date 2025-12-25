package service

import (
	"context"

	"go_project_layout/internal/infra/kafka"
	"go_project_layout/internal/model"
	"go_project_layout/internal/repository"
)

type AlbumService struct {
	albumRepository repository.AlbumRepository
	kafkaProducer   *kafka.AlbumProducer
}

func NewAlbumService(albumRepository repository.AlbumRepository, kafkaProducer *kafka.AlbumProducer) *AlbumService {
	return &AlbumService{
		albumRepository: albumRepository,
		kafkaProducer:   kafkaProducer,
	}
}

func (albumService *AlbumService) GetAlbums(ctx context.Context) ([]model.Album, error) {
	return albumService.albumRepository.GetAlbums(ctx)
}

func (albumService *AlbumService) GetAlbumsWithPagination(ctx context.Context, page, limit int) ([]model.Album, int64, error) {
	return albumService.albumRepository.GetAlbumsWithPagination(ctx, page, limit)
}
