package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/repository"
)

// ProgressHandler handles progress tracking endpoints.
type ProgressHandler struct {
	repo *repository.Postgres
}

// NewProgressHandler creates a new ProgressHandler.
func NewProgressHandler(repo *repository.Postgres) *ProgressHandler {
	return &ProgressHandler{repo: repo}
}

// GetProgress returns the progress for a specific lesson.
// GET /api/progress/:lessonId
func (h *ProgressHandler) GetProgress(c *gin.Context) {
	userID := c.GetString("userID")
	lessonID := c.Param("lessonId")

	progress, err := h.repo.GetProgress(userID, lessonID)
	if err != nil {
		// No progress yet — return defaults
		c.JSON(http.StatusOK, ProgressResponse{
			DriveFileID:     lessonID,
			PositionSeconds: 0,
			Completed:       false,
		})
		return
	}

	c.JSON(http.StatusOK, ProgressResponse{
		DriveFileID:     progress.DriveFileID,
		PositionSeconds: progress.PositionSeconds,
		Completed:       progress.Completed,
	})
}

// UpdateProgress creates or updates progress for a lesson.
// PUT /api/progress/:lessonId
func (h *ProgressHandler) UpdateProgress(c *gin.Context) {
	userID := c.GetString("userID")
	lessonID := c.Param("lessonId")

	var req UpdateProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	progress, err := h.repo.UpsertProgress(userID, req.AccountID, lessonID, req.PositionSeconds, req.Completed)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to update progress"})
		return
	}

	c.JSON(http.StatusOK, ProgressResponse{
		DriveFileID:     progress.DriveFileID,
		PositionSeconds: progress.PositionSeconds,
		Completed:       progress.Completed,
	})
}

// GetBatchProgress returns completion status for multiple lessons.
// POST /api/progress/batch
func (h *ProgressHandler) GetBatchProgress(c *gin.Context) {
	userID := c.GetString("userID")
	var req BatchProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request"})
		return
	}

	progress, err := h.repo.GetBatchProgress(userID, req.FileIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to get progress"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"progress": progress})
}
