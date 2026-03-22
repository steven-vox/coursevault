package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/stevenvo/coursevault/be/internal/domain"
)

// Postgres handles all database operations via GORM.
type Postgres struct {
	db *gorm.DB
}

// NewPostgres creates a new Postgres repository.
func NewPostgres(db *gorm.DB) *Postgres {
	return &Postgres{db: db}
}

// ---------- Users ----------

// FindUserByEmail returns a user by email, or nil if not found.
func (r *Postgres) FindUserByEmail(email string) (*domain.User, error) {
	var u domain.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, fmt.Errorf("find user by email %q: %w", email, err)
	}
	return &u, nil
}

// FindUserByID returns a user by ID.
func (r *Postgres) FindUserByID(id string) (*domain.User, error) {
	var u domain.User
	if err := r.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("find user by id %q: %w", id, err)
	}
	return &u, nil
}

// UpsertUser creates or updates a user by email.
func (r *Postgres) UpsertUser(email, name, avatarURL string) (*domain.User, error) {
	u := domain.User{
		Email:     email,
		Name:      name,
		AvatarURL: avatarURL,
	}

	result := r.db.
		Where("email = ?", email).
		Attrs(domain.User{Email: email}).
		Assign(domain.User{Name: name, AvatarURL: avatarURL}).
		FirstOrCreate(&u)

	if result.Error != nil {
		return nil, fmt.Errorf("upsert user %q: %w", email, result.Error)
	}

	// If the record already existed, update it
	if result.RowsAffected == 0 {
		if err := r.db.Model(&u).Updates(map[string]interface{}{
			"name":       name,
			"avatar_url": avatarURL,
		}).Error; err != nil {
			return nil, fmt.Errorf("update existing user %q: %w", email, err)
		}
	}

	return &u, nil
}

// ---------- Google Accounts ----------

// UpsertGoogleAccount creates or updates a linked Google account.
func (r *Postgres) UpsertGoogleAccount(userID, googleID, email, accessToken, refreshToken string, tokenExpiry time.Time) (*domain.GoogleAccount, error) {
	a := domain.GoogleAccount{
		UserID:       userID,
		GoogleID:     googleID,
		Email:        email,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenExpiry:  tokenExpiry,
	}

	result := r.db.
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "google_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"access_token", "refresh_token", "token_expiry"}),
		}).
		Create(&a)

	if result.Error != nil {
		return nil, fmt.Errorf("upsert google account %q: %w", googleID, result.Error)
	}

	// Reload to get the full record (including DB-generated ID)
	if err := r.db.Where("google_id = ?", googleID).First(&a).Error; err != nil {
		return nil, fmt.Errorf("reload google account %q: %w", googleID, err)
	}

	return &a, nil
}

// FindAccountsByUserID returns all Google accounts linked to a user.
func (r *Postgres) FindAccountsByUserID(userID string) ([]domain.GoogleAccount, error) {
	var accounts []domain.GoogleAccount
	if err := r.db.Where("user_id = ?", userID).Order("created_at").Find(&accounts).Error; err != nil {
		return nil, fmt.Errorf("find accounts for user %q: %w", userID, err)
	}
	return accounts, nil
}

// FindAccountByID returns a single account by ID, scoped to a user.
func (r *Postgres) FindAccountByID(userID, accountID string) (*domain.GoogleAccount, error) {
	var a domain.GoogleAccount
	if err := r.db.Where("id = ? AND user_id = ?", accountID, userID).First(&a).Error; err != nil {
		return nil, fmt.Errorf("find account %q for user %q: %w", accountID, userID, err)
	}
	return &a, nil
}

// DeleteAccount removes a linked Google account.
func (r *Postgres) DeleteAccount(userID, accountID string) error {
	result := r.db.Where("id = ? AND user_id = ?", accountID, userID).Delete(&domain.GoogleAccount{})
	if result.Error != nil {
		return fmt.Errorf("delete account %q for user %q: %w", accountID, userID, result.Error)
	}
	return nil
}

// ---------- Progress ----------

// GetProgress returns progress for a specific lesson.
func (r *Postgres) GetProgress(userID, driveFileID string) (*domain.Progress, error) {
	var p domain.Progress
	if err := r.db.Where("user_id = ? AND drive_file_id = ?", userID, driveFileID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("get progress for user %q file %q: %w", userID, driveFileID, err)
	}
	return &p, nil
}

// UpsertProgress creates or updates progress for a lesson.
func (r *Postgres) UpsertProgress(userID, accountID, driveFileID string, positionSeconds int, completed bool) (*domain.Progress, error) {
	p := domain.Progress{
		UserID:          userID,
		AccountID:       accountID,
		DriveFileID:     driveFileID,
		PositionSeconds: positionSeconds,
		Completed:       completed,
	}

	result := r.db.
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "drive_file_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"position_seconds", "completed", "updated_at"}),
		}).
		Create(&p)

	if result.Error != nil {
		return nil, fmt.Errorf("upsert progress for user %q file %q: %w", userID, driveFileID, result.Error)
	}

	// Reload to get the full record
	if err := r.db.Where("user_id = ? AND drive_file_id = ?", userID, driveFileID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("reload progress for user %q file %q: %w", userID, driveFileID, err)
	}

	return &p, nil
}

// ---------- Notes ----------

// ListNotes returns all notes for a user, optionally filtered by lesson.
func (r *Postgres) ListNotes(userID, driveFileID string) ([]domain.Note, error) {
	var notes []domain.Note
	q := r.db.Where("user_id = ?", userID)
	if driveFileID != "" {
		q = q.Where("drive_file_id = ?", driveFileID).Order("timestamp_seconds")
	} else {
		q = q.Order("created_at DESC")
	}
	if err := q.Find(&notes).Error; err != nil {
		return nil, fmt.Errorf("list notes for user %q: %w", userID, err)
	}
	return notes, nil
}

// CreateNote inserts a new note.
func (r *Postgres) CreateNote(userID, accountID, driveFileID string, timestampSeconds int, content string) (*domain.Note, error) {
	n := domain.Note{
		UserID:           userID,
		AccountID:        accountID,
		DriveFileID:      driveFileID,
		TimestampSeconds: timestampSeconds,
		Content:          content,
	}
	if err := r.db.Create(&n).Error; err != nil {
		return nil, fmt.Errorf("create note for user %q: %w", userID, err)
	}
	return &n, nil
}

// UpdateNote updates a note's content.
func (r *Postgres) UpdateNote(userID, noteID, content string) (*domain.Note, error) {
	var n domain.Note
	if err := r.db.Where("id = ? AND user_id = ?", noteID, userID).First(&n).Error; err != nil {
		return nil, fmt.Errorf("find note %q for user %q: %w", noteID, userID, err)
	}
	if err := r.db.Model(&n).Update("content", content).Error; err != nil {
		return nil, fmt.Errorf("update note %q: %w", noteID, err)
	}
	return &n, nil
}

// DeleteNote removes a note.
func (r *Postgres) DeleteNote(userID, noteID string) error {
	result := r.db.Where("id = ? AND user_id = ?", noteID, userID).Delete(&domain.Note{})
	if result.Error != nil {
		return fmt.Errorf("delete note %q for user %q: %w", noteID, userID, result.Error)
	}
	return nil
}

// ---------- Bookmarks ----------

// ListBookmarks returns all bookmarks for a user, optionally filtered by lesson.
func (r *Postgres) ListBookmarks(userID, driveFileID string) ([]domain.Bookmark, error) {
	var bookmarks []domain.Bookmark
	q := r.db.Where("user_id = ?", userID)
	if driveFileID != "" {
		q = q.Where("drive_file_id = ?", driveFileID).Order("timestamp_seconds")
	} else {
		q = q.Order("created_at DESC")
	}
	if err := q.Find(&bookmarks).Error; err != nil {
		return nil, fmt.Errorf("list bookmarks for user %q: %w", userID, err)
	}
	return bookmarks, nil
}

// CreateBookmark inserts a new bookmark.
func (r *Postgres) CreateBookmark(userID, accountID, driveFileID, title string, timestampSeconds int) (*domain.Bookmark, error) {
	b := domain.Bookmark{
		UserID:           userID,
		AccountID:        accountID,
		DriveFileID:      driveFileID,
		Title:            title,
		TimestampSeconds: timestampSeconds,
	}
	if err := r.db.Create(&b).Error; err != nil {
		return nil, fmt.Errorf("create bookmark for user %q: %w", userID, err)
	}
	return &b, nil
}

// DeleteBookmark removes a bookmark.
func (r *Postgres) DeleteBookmark(userID, bookmarkID string) error {
	result := r.db.Where("id = ? AND user_id = ?", bookmarkID, userID).Delete(&domain.Bookmark{})
	if result.Error != nil {
		return fmt.Errorf("delete bookmark %q for user %q: %w", bookmarkID, userID, result.Error)
	}
	return nil
}
