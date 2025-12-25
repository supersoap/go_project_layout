//go:build wireinject
// +build wireinject

//go:generate go run github.com/google/wire/cmd/wire

package main

import (
	albumapp "go_project_layout/internal/application/album"
	"go_project_layout/internal/config"
	"go_project_layout/internal/domain/service"
	"go_project_layout/internal/infra/db/mysql"
	"go_project_layout/internal/infra/kafka"
	"go_project_layout/internal/router/http"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

// AppResult wraps router and config to return both from InitializeApp
type AppResult struct {
	Router *gin.Engine
	Config *config.Config
}

// provideDBConfig extracts DBConfig from Config
func provideDBConfig(cfg *config.Config) config.DBConfig {
	return cfg.DBConfig
}

func provideKafkaConfig(cfg *config.Config) config.KafkaConfig {
	return cfg.KafkaConfig
}

func provideAlbumTopic(cfg config.KafkaConfig) string {
	if cfg.Topics.AlbumCreated == "" {
		panic("kafka topic album_created is required")
	}
	return cfg.Topics.AlbumCreated
}

// provideAppResult creates AppResult from router and config
func provideAppResult(router *gin.Engine, cfg *config.Config) *AppResult {
	return &AppResult{
		Router: router,
		Config: cfg,
	}
}

// InitializeApp returns AppResult containing both router and config to avoid loading config twice
func InitializeApp() (*AppResult, error) {
	wire.Build(
		// Config
		config.LoadConfig,
		provideDBConfig,
		provideKafkaConfig,

		mysql.ConnectDB,

		provideAlbumTopic,
		kafka.NewAlbumProducer,

		// Repository
		mysql.NewAlbumRepository,

		// Service
		service.NewAlbumService,

		// Application
		albumapp.NewAlbumApplication,

		// Router (receives application, creates handler internally)
		http.NewRouter,

		// AppResult
		provideAppResult,
	)

	return nil, nil
}
