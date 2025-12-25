package http

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"

	albumapp "go_project_layout/internal/application/album"
	"go_project_layout/internal/config"
	"go_project_layout/internal/router/http/handler"
	"go_project_layout/internal/router/http/middleware"
)

func NewRouter(albumApplication *albumapp.AlbumApplication, cfg *config.Config) *gin.Engine {
	router := gin.Default()

	logger := middleware.BuildLogger(cfg.Environment)

	router.Use(requestid.New())
	router.Use(middleware.GinZapLogger(logger))
	router.Use(gin.Recovery())
	router.Use(cors.Default())

	// Initialize handlers
	albumHandler := handler.NewAlbumHandler(albumApplication)

	setUpRoutes(router, albumHandler)
	return router
}

func setUpRoutes(router *gin.Engine, albumHandler *handler.AlbumHandler) {
	router.GET("/albums", albumHandler.GetAlbums)
}
