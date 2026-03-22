package handler

import "time"

// ---------- Auth DTOs ----------

// GoogleAuthRequest is the request body for POST /api/auth/google.
type GoogleAuthRequest struct {
	IDToken     string `json:"id_token" binding:"required"`
	AccessToken string `json:"access_token" binding:"required"`
}

// AuthResponse is the response for successful authentication.
type AuthResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserResponse is a safe representation of a user (no sensitive fields).
type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

// ---------- Account DTOs ----------

// AccountResponse is a safe representation of a linked Google account.
type AccountResponse struct {
	ID        string    `json:"id"`
	GoogleID  string    `json:"google_id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// ---------- Course DTOs ----------

// CreateCourseRequest is the request body for POST /api/courses.
type CreateCourseRequest struct {
	AccountID     string `json:"account_id" binding:"required"`
	DriveFolderID string `json:"drive_folder_id" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
}

// UpdateCourseRequest is the request body for PUT /api/courses/:id.
type UpdateCourseRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// CourseResponse is the response for course endpoints.
type CourseResponse struct {
	ID            string    `json:"id"`
	AccountID     string    `json:"account_id"`
	AccountEmail  string    `json:"account_email"`
	DriveFolderID string    `json:"drive_folder_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

// ---------- Progress DTOs ----------

// UpdateProgressRequest is the request body for PUT /api/progress/:lessonId.
type UpdateProgressRequest struct {
	AccountID       string `json:"account_id" binding:"required"`
	PositionSeconds int    `json:"position_seconds"`
	Completed       bool   `json:"completed"`
}

// ProgressResponse is the response for progress endpoints.
type ProgressResponse struct {
	DriveFileID     string `json:"drive_file_id"`
	PositionSeconds int    `json:"position_seconds"`
	Completed       bool   `json:"completed"`
}

// BatchProgressRequest is the request body for POST /api/progress/batch.
type BatchProgressRequest struct {
	FileIDs []string `json:"file_ids" binding:"required"`
}

// CourseStatsResponse is the response for GET /api/courses/:id/stats.
type CourseStatsResponse struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Percent   int `json:"percent"`
}

// ---------- Note DTOs ----------

// CreateNoteRequest is the request body for POST /api/notes.
type CreateNoteRequest struct {
	AccountID        string `json:"account_id" binding:"required"`
	DriveFileID      string `json:"drive_file_id" binding:"required"`
	TimestampSeconds int    `json:"timestamp_seconds"`
	Content          string `json:"content" binding:"required"`
}

// UpdateNoteRequest is the request body for PUT /api/notes/:id.
type UpdateNoteRequest struct {
	Content string `json:"content" binding:"required"`
}

// NoteResponse is the response for note endpoints.
type NoteResponse struct {
	ID               string    `json:"id"`
	DriveFileID      string    `json:"drive_file_id"`
	TimestampSeconds int       `json:"timestamp_seconds"`
	Content          string    `json:"content"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ---------- Bookmark DTOs ----------

// CreateBookmarkRequest is the request body for POST /api/bookmarks.
type CreateBookmarkRequest struct {
	AccountID        string `json:"account_id" binding:"required"`
	DriveFileID      string `json:"drive_file_id" binding:"required"`
	Title            string `json:"title" binding:"required"`
	TimestampSeconds int    `json:"timestamp_seconds"`
}

// BookmarkResponse is the response for bookmark endpoints.
type BookmarkResponse struct {
	ID               string    `json:"id"`
	DriveFileID      string    `json:"drive_file_id"`
	Title            string    `json:"title"`
	TimestampSeconds int       `json:"timestamp_seconds"`
	CreatedAt        time.Time `json:"created_at"`
}

// ---------- Error Response ----------

// ErrorResponse is the standard error response structure.
type ErrorResponse struct {
	Error string `json:"error"`
}
