package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/domain"
	"github.com/stevenvo/coursevault/be/internal/repository"
	"github.com/stevenvo/coursevault/be/internal/service"
)

// CourseHandler handles course CRUD and Drive browsing endpoints.
type CourseHandler struct {
	drive *service.Drive
	repo  *repository.Postgres
}

// NewCourseHandler creates a new CourseHandler.
func NewCourseHandler(drive *service.Drive, repo *repository.Postgres) *CourseHandler {
	return &CourseHandler{drive: drive, repo: repo}
}

// ListCourses returns all saved courses for the authenticated user.
// GET /api/courses
func (h *CourseHandler) ListCourses(c *gin.Context) {
	userID := c.GetString("userID")
	courses, err := h.repo.FindCoursesByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list courses"})
		return
	}

	// Build response with account emails
	resp := make([]CourseResponse, len(courses))
	for i, co := range courses {
		resp[i] = CourseResponse{
			ID:            co.ID,
			AccountID:     co.AccountID,
			DriveFolderID: co.DriveFolderID,
			Name:          co.Name,
			Description:   co.Description,
			CreatedAt:     co.CreatedAt,
		}
		// Fetch account email for display
		if acct, err := h.repo.FindAccountByID(userID, co.AccountID); err == nil {
			resp[i].AccountEmail = acct.Email
		}
	}

	c.JSON(http.StatusOK, gin.H{"courses": resp})
}

// CreateCourse adds a new course linked to a Drive folder and Google account.
// POST /api/courses
func (h *CourseHandler) CreateCourse(c *gin.Context) {
	userID := c.GetString("userID")
	var req CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request: " + err.Error()})
		return
	}

	// Verify account belongs to user
	account, err := h.repo.FindAccountByID(userID, req.AccountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	course := domain.Course{
		UserID:        userID,
		AccountID:     req.AccountID,
		DriveFolderID: req.DriveFolderID,
		Name:          req.Name,
		Description:   req.Description,
	}
	if err := h.repo.CreateCourse(&course); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create course"})
		return
	}

	c.JSON(http.StatusCreated, CourseResponse{
		ID:            course.ID,
		AccountID:     course.AccountID,
		AccountEmail:  account.Email,
		DriveFolderID: course.DriveFolderID,
		Name:          course.Name,
		Description:   course.Description,
		CreatedAt:     course.CreatedAt,
	})
}

// UpdateCourse updates a course's name and description.
// PUT /api/courses/:id
func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	userID := c.GetString("userID")
	courseID := c.Param("id")
	var req UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request: " + err.Error()})
		return
	}

	course, err := h.repo.UpdateCourse(userID, courseID, req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "course not found"})
		return
	}

	c.JSON(http.StatusOK, CourseResponse{
		ID:            course.ID,
		AccountID:     course.AccountID,
		DriveFolderID: course.DriveFolderID,
		Name:          course.Name,
		Description:   course.Description,
		CreatedAt:     course.CreatedAt,
	})
}

// DeleteCourse removes a course.
// DELETE /api/courses/:id
func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	userID := c.GetString("userID")
	courseID := c.Param("id")
	if err := h.repo.DeleteCourse(userID, courseID); err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "course not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "course deleted"})
}

// GetSections lists subfolders inside a course's Drive folder.
// Uses the course's linked Google account automatically.
// GET /api/courses/:id/sections
func (h *CourseHandler) GetSections(c *gin.Context) {
	userID := c.GetString("userID")
	courseID := c.Param("id")

	course, err := h.repo.FindCourseByID(userID, courseID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "course not found"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, course.AccountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	sections, err := h.drive.ListSections(c.Request.Context(), account.AccessToken, course.AccountID, course.DriveFolderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list sections"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"sections": sections})
}

// GetLessons lists video files inside a section folder.
// Uses the course's linked Google account automatically.
// GET /api/courses/:id/sections/:sectionId/lessons
func (h *CourseHandler) GetLessons(c *gin.Context) {
	userID := c.GetString("userID")
	courseID := c.Param("id")
	sectionID := c.Param("sectionId")

	course, err := h.repo.FindCourseByID(userID, courseID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "course not found"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, course.AccountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	lessons, err := h.drive.ListLessons(c.Request.Context(), account.AccessToken, course.AccountID, sectionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list lessons"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"lessons": lessons, "account_id": course.AccountID})
}

// GetEmbedURL returns the embed URL for a lesson.
// GET /api/lessons/:id/embed
func (h *CourseHandler) GetEmbedURL(c *gin.Context) {
	fileID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"embed_url": service.EmbedURL(fileID)})
}

// GetCourseStats returns completion stats for a course.
// GET /api/courses/:id/stats
func (h *CourseHandler) GetCourseStats(c *gin.Context) {
	userID := c.GetString("userID")
	courseID := c.Param("id")

	course, err := h.repo.FindCourseByID(userID, courseID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "course not found"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, course.AccountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	ctx := c.Request.Context()

	// Get all sections
	sections, err := h.drive.ListSections(ctx, account.AccessToken, course.AccountID, course.DriveFolderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list sections"})
		return
	}

	// Collect all lesson IDs across all sections
	var allFileIDs []string
	for _, s := range sections {
		lessons, err := h.drive.ListLessons(ctx, account.AccessToken, course.AccountID, s.ID)
		if err != nil {
			continue
		}
		for _, l := range lessons {
			allFileIDs = append(allFileIDs, l.ID)
		}
	}

	total := len(allFileIDs)
	completed := 0
	if total > 0 {
		completed, _ = h.repo.CountCompletedLessons(userID, allFileIDs)
	}

	percent := 0
	if total > 0 {
		percent = (completed * 100) / total
	}

	c.JSON(http.StatusOK, CourseStatsResponse{
		Total:     total,
		Completed: completed,
		Percent:   percent,
	})
}
