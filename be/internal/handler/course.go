package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/repository"
	"github.com/stevenvo/coursevault/be/internal/service"
)

// CourseHandler handles course/section/lesson endpoints.
type CourseHandler struct {
	drive *service.Drive
	repo  *repository.Postgres
}

// NewCourseHandler creates a new CourseHandler.
func NewCourseHandler(drive *service.Drive, repo *repository.Postgres) *CourseHandler {
	return &CourseHandler{drive: drive, repo: repo}
}

// GetCourses lists top-level folders from a Google account's Drive.
// GET /api/courses?account_id=...
func (h *CourseHandler) GetCourses(c *gin.Context) {
	userID := c.GetString("userID")
	accountID := c.Query("account_id")
	if accountID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "account_id is required"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	courses, err := h.drive.ListCourses(c.Request.Context(), account.AccessToken, accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"courses": courses})
}

// GetSections lists subfolders inside a course folder.
// GET /api/courses/:id/sections?account_id=...
func (h *CourseHandler) GetSections(c *gin.Context) {
	userID := c.GetString("userID")
	courseID := c.Param("id")
	accountID := c.Query("account_id")
	if accountID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "account_id is required"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	sections, err := h.drive.ListSections(c.Request.Context(), account.AccessToken, accountID, courseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list sections"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"sections": sections})
}

// GetLessons lists video files inside a section folder.
// GET /api/courses/:id/sections/:sectionId/lessons?account_id=...
func (h *CourseHandler) GetLessons(c *gin.Context) {
	userID := c.GetString("userID")
	sectionID := c.Param("sectionId")
	accountID := c.Query("account_id")
	if accountID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "account_id is required"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	lessons, err := h.drive.ListLessons(c.Request.Context(), account.AccessToken, accountID, sectionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list lessons"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"lessons": lessons})
}

// GetEmbedURL returns the embed URL for a lesson.
// GET /api/lessons/:id/embed
func (h *CourseHandler) GetEmbedURL(c *gin.Context) {
	fileID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"embed_url": service.EmbedURL(fileID)})
}

// ---------- Accounts ----------

// AccountHandler handles Google account management endpoints.
type AccountHandler struct {
	repo *repository.Postgres
}

// NewAccountHandler creates a new AccountHandler.
func NewAccountHandler(repo *repository.Postgres) *AccountHandler {
	return &AccountHandler{repo: repo}
}

// ListAccounts returns all linked Google accounts for the authenticated user.
// GET /api/accounts
func (h *AccountHandler) ListAccounts(c *gin.Context) {
	userID := c.GetString("userID")
	accounts, err := h.repo.FindAccountsByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list accounts"})
		return
	}

	// Map domain accounts to DTOs (hide tokens)
	resp := make([]AccountResponse, len(accounts))
	for i, a := range accounts {
		resp[i] = AccountResponse{
			ID:        a.ID,
			GoogleID:  a.GoogleID,
			Email:     a.Email,
			CreatedAt: a.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"accounts": resp})
}

// DeleteAccount unlinks a Google account.
// DELETE /api/accounts/:id
func (h *AccountHandler) DeleteAccount(c *gin.Context) {
	userID := c.GetString("userID")
	accountID := c.Param("id")
	if err := h.repo.DeleteAccount(userID, accountID); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to delete account"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "account unlinked"})
}
