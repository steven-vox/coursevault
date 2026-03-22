package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/repository"
)

// NoteHandler handles note CRUD endpoints.
type NoteHandler struct {
	repo *repository.Postgres
}

// NewNoteHandler creates a new NoteHandler.
func NewNoteHandler(repo *repository.Postgres) *NoteHandler {
	return &NoteHandler{repo: repo}
}

// ListNotes returns all notes for the user, optionally filtered by lesson.
// GET /api/notes?drive_file_id=...
func (h *NoteHandler) ListNotes(c *gin.Context) {
	userID := c.GetString("userID")
	driveFileID := c.Query("drive_file_id")

	notes, err := h.repo.ListNotes(userID, driveFileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list notes"})
		return
	}

	// Map domain notes to DTOs
	resp := make([]NoteResponse, len(notes))
	for i, n := range notes {
		resp[i] = NoteResponse{
			ID:               n.ID,
			DriveFileID:      n.DriveFileID,
			TimestampSeconds: n.TimestampSeconds,
			Content:          n.Content,
			CreatedAt:        n.CreatedAt,
			UpdatedAt:        n.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"notes": resp})
}

// CreateNote creates a new note.
// POST /api/notes
func (h *NoteHandler) CreateNote(c *gin.Context) {
	userID := c.GetString("userID")

	var req CreateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	note, err := h.repo.CreateNote(userID, req.AccountID, req.DriveFileID, req.TimestampSeconds, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create note"})
		return
	}

	c.JSON(http.StatusCreated, NoteResponse{
		ID:               note.ID,
		DriveFileID:      note.DriveFileID,
		TimestampSeconds: note.TimestampSeconds,
		Content:          note.Content,
		CreatedAt:        note.CreatedAt,
		UpdatedAt:        note.UpdatedAt,
	})
}

// UpdateNote updates a note's content.
// PUT /api/notes/:id
func (h *NoteHandler) UpdateNote(c *gin.Context) {
	userID := c.GetString("userID")
	noteID := c.Param("id")

	var req UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	note, err := h.repo.UpdateNote(userID, noteID, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to update note"})
		return
	}

	c.JSON(http.StatusOK, NoteResponse{
		ID:               note.ID,
		DriveFileID:      note.DriveFileID,
		TimestampSeconds: note.TimestampSeconds,
		Content:          note.Content,
		CreatedAt:        note.CreatedAt,
		UpdatedAt:        note.UpdatedAt,
	})
}

// DeleteNote removes a note.
// DELETE /api/notes/:id
func (h *NoteHandler) DeleteNote(c *gin.Context) {
	userID := c.GetString("userID")
	noteID := c.Param("id")

	if err := h.repo.DeleteNote(userID, noteID); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to delete note"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "note deleted"})
}
