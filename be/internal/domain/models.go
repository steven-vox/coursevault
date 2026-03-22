package domain

import (
	"time"

	"gorm.io/gorm"
)

// User represents a person using the app.
type User struct {
	ID        string         `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Name      string         `gorm:"not null;default:''" json:"name"`
	AvatarURL string         `gorm:"not null;default:''" json:"avatar_url"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// GoogleAccount represents a linked Google account with OAuth tokens.
type GoogleAccount struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID       string    `gorm:"type:uuid;not null;index" json:"user_id"`
	GoogleID     string    `gorm:"uniqueIndex;not null" json:"google_id"`
	Email        string    `gorm:"not null" json:"email"`
	AccessToken  string    `gorm:"not null;default:''" json:"-"`
	RefreshToken string    `gorm:"not null;default:''" json:"-"`
	TokenExpiry  time.Time `gorm:"not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`

	// Associations
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// Course represents a user-managed course, stored in PostgreSQL.
// Each course links to a Google account and a specific Drive folder.
type Course struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID        string    `gorm:"type:uuid;not null;index" json:"user_id"`
	AccountID     string    `gorm:"type:uuid;not null" json:"account_id"`
	DriveFolderID string    `gorm:"not null" json:"drive_folder_id"`
	Name          string    `gorm:"not null" json:"name"`
	Description   string    `gorm:"not null;default:''" json:"description"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Associations
	User    User          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Account GoogleAccount `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
}

// Section represents a subfolder inside a course folder.
// Not stored in DB — comes from Drive API, cached in Redis.
type Section struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CourseID string `json:"course_id"`
}

// Lesson represents a video file inside a section folder.
// Not stored in DB — comes from Drive API, cached in Redis.
type Lesson struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SectionID string `json:"section_id"`
	MimeType  string `json:"mime_type"`
	EmbedURL  string `json:"embed_url"`
}

// Progress tracks per-lesson playback position and completion status.
type Progress struct {
	ID              string    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID          string    `gorm:"type:uuid;not null;uniqueIndex:idx_progress_user_file" json:"user_id"`
	AccountID       string    `gorm:"type:uuid;not null" json:"account_id"`
	DriveFileID     string    `gorm:"not null;uniqueIndex:idx_progress_user_file" json:"drive_file_id"`
	PositionSeconds int       `gorm:"not null;default:0" json:"position_seconds"`
	Completed       bool      `gorm:"not null;default:false" json:"completed"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Associations
	User    User          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Account GoogleAccount `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
}

// Note is a timestamped text note on a lesson.
type Note struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID           string    `gorm:"type:uuid;not null;index:idx_notes_user_file" json:"user_id"`
	AccountID        string    `gorm:"type:uuid;not null" json:"account_id"`
	DriveFileID      string    `gorm:"not null;index:idx_notes_user_file" json:"drive_file_id"`
	TimestampSeconds int       `gorm:"not null;default:0" json:"timestamp_seconds"`
	Content          string    `gorm:"not null;default:''" json:"content"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Associations
	User    User          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Account GoogleAccount `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
}

// Bookmark is a named timestamp on a lesson for quick navigation.
type Bookmark struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID           string    `gorm:"type:uuid;not null;index:idx_bookmarks_user_file" json:"user_id"`
	AccountID        string    `gorm:"type:uuid;not null" json:"account_id"`
	DriveFileID      string    `gorm:"not null;index:idx_bookmarks_user_file" json:"drive_file_id"`
	Title            string    `gorm:"not null;default:''" json:"title"`
	TimestampSeconds int       `gorm:"not null;default:0" json:"timestamp_seconds"`
	CreatedAt        time.Time `json:"created_at"`

	// Associations
	User    User          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Account GoogleAccount `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
}
