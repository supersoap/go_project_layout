package handler

import (
	"log"
	"net/http"
	"time"

	albumApp "go_project_layout/internal/application/album"
	albumReq "go_project_layout/internal/dto/req"
	albumResp "go_project_layout/internal/dto/resp"

	"github.com/gin-gonic/gin"
)

type AlbumHandler struct {
	albumApplication *albumApp.AlbumApplication
}

func NewAlbumHandler(albumApplication *albumApp.AlbumApplication) *AlbumHandler {
	return &AlbumHandler{albumApplication: albumApplication}
}

func (h *AlbumHandler) GetAlbums(c *gin.Context) {
	startTime := time.Now()

	var req albumReq.GetAlbumsRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	bindTime := time.Since(startTime)
	queryStart := time.Now()

	// Get context from request for cancellation/timeout support
	ctx := c.Request.Context()

	albums, total, err := h.albumApplication.GetAlbumsWithPagination(ctx, req.Page, req.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	queryTime := time.Since(queryStart)
	responseStart := time.Now()

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	// Build response
	response := albumResp.GetAlbumsResponse{
		Data:       albums,
		Page:       req.Page,
		Limit:      req.Limit,
		Total:      total,
		TotalPages: totalPages,
	}

	responseTime := time.Since(responseStart)
	jsonStart := time.Now()

	c.JSON(http.StatusOK, response)

	jsonTime := time.Since(jsonStart)
	totalTime := time.Since(startTime)

	// Log timing breakdown
	log.Printf("[TIMING] Bind: %v, Query: %v, Response Build: %v, JSON: %v, Total: %v",
		bindTime, queryTime, responseTime, jsonTime, totalTime)
}
