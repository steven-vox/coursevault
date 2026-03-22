package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/repository"
)

// BookmarkHandler handles bookmark CRUD endpoints.
type BookmarkHandler struct {
	repo *repository.Postgres
}

// NewBookmarkHandler creates a new BookmarkHandler.
func NewBookmarkHandler(repo *repository.Postgres) *BookmarkHandler {
	return &BookmarkHandler{repo: repo}
}

// ListBookmarks returns all bookmarks for the user, optionally filtered by lesson.
// GET /api/bookmarks?drive_file_id=...
func (h *BookmarkHandler) ListBookmarks(c *gin.Context) {
	userID := c.GetString("userID")
	driveFileID := c.Query("drive_file_id")

	bookmarks, err := h.repo.ListBookmarks(userID, driveFileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list bookmarks"})
		return
	}

	// Map domain bookmarks to DTOs
	resp := make([]BookmarkResponse, len(bookmarks))
	for i, b := range bookmarks {
		resp[i] = BookmarkResponse{
			ID:               b.ID,
			DriveFileID:      b.DriveFileID,
			Title:            b.Title,
			TimestampSeconds: b.TimestampSeconds,
			CreatedAt:        b.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"bookmarks": resp})
}

// CreateBookmark creates a new bookmark.
// POST /api/bookmarks
func (h *BookmarkHandler) CreateBookmark(c *gin.Context) {
	userID := c.GetString("userID")

	var req CreateBookmarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	bookmark, err := h.repo.CreateBookmark(userID, req.AccountID, req.DriveFileID, req.Title, req.TimestampSeconds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create bookmark"})
		return
	}

	c.JSON(http.StatusCreated, BookmarkResponse{
		ID:               bookmark.ID,
		DriveFileID:      bookmark.DriveFileID,
		Title:            bookmark.Title,
		TimestampSeconds: bookmark.TimestampSeconds,
		CreatedAt:        bookmark.CreatedAt,
	})
}

// DeleteBookmark removes a bookmark.
// DELETE /api/bookmarks/:id
func (h *BookmarkHandler) DeleteBookmark(c *gin.Context) {
	userID := c.GetString("userID")
	bookmarkID := c.Param("id")

	if err := h.repo.DeleteBookmark(userID, bookmarkID); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to delete bookmark"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "bookmark deleted"})
}
