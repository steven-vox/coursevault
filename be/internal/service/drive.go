package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/stevenvo/coursevault/be/internal/domain"
	"golang.org/x/oauth2"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// Drive handles Google Drive API operations.
type Drive struct {
	cache *Cache
}

// NewDrive creates a new Drive service.
func NewDrive(cache *Cache) *Drive {
	return &Drive{cache: cache}
}

// driveService creates a Drive API client from an access token.
func (d *Drive) driveService(ctx context.Context, accessToken string) (*drive.Service, error) {
	tokenSource := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	srv, err := drive.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create drive service: %w", err)
	}
	return srv, nil
}

// Cache key builders — separate namespaces to prevent collision
// when a virtual section reuses the course folder ID.
func coursesCacheKey(accountID string) string {
	return fmt.Sprintf("drive:courses:%s", accountID)
}

func sectionsCacheKey(accountID, courseID string) string {
	return fmt.Sprintf("drive:sections:%s:%s", accountID, courseID)
}

func lessonsCacheKey(accountID, sectionID string) string {
	return fmt.Sprintf("drive:lessons:%s:%s", accountID, sectionID)
}

// ListCourses returns the top-level folders in the user's Drive (= courses).
func (d *Drive) ListCourses(ctx context.Context, accessToken, accountID string) ([]domain.Course, error) {
	key := coursesCacheKey(accountID)

	// Check cache first
	if cached, err := d.cache.Get(ctx, key); err == nil && cached != nil {
		var courses []domain.Course
		if json.Unmarshal(cached, &courses) == nil {
			return courses, nil
		}
	}

	srv, err := d.driveService(ctx, accessToken)
	if err != nil {
		return nil, err
	}

	var courses []domain.Course
	pageToken := ""
	for {
		q := srv.Files.List().
			Q("'root' in parents AND mimeType = 'application/vnd.google-apps.folder' AND trashed = false").
			Fields("nextPageToken, files(id, name)").
			OrderBy("name").
			PageSize(100)
		if pageToken != "" {
			q = q.PageToken(pageToken)
		}

		res, err := q.Do()
		if err != nil {
			return nil, fmt.Errorf("failed to list courses: %w", err)
		}

		for _, f := range res.Files {
			courses = append(courses, domain.Course{
				ID:        f.Id,
				Name:      f.Name,
				AccountID: accountID,
			})
		}

		pageToken = res.NextPageToken
		if pageToken == "" {
			break
		}
	}

	// Cache the result
	_ = d.cache.Set(ctx, key, courses)

	return courses, nil
}

// ListSections returns the subfolders inside a course folder (= sections).
// If the course has no subfolders but contains video files directly,
// a virtual "All Lessons" section is returned pointing to the course folder.
func (d *Drive) ListSections(ctx context.Context, accessToken, accountID, courseID string) ([]domain.Section, error) {
	key := sectionsCacheKey(accountID, courseID)

	if cached, err := d.cache.Get(ctx, key); err == nil && cached != nil {
		var sections []domain.Section
		if json.Unmarshal(cached, &sections) == nil {
			return sections, nil
		}
	}

	srv, err := d.driveService(ctx, accessToken)
	if err != nil {
		return nil, err
	}

	var sections []domain.Section
	pageToken := ""
	for {
		q := srv.Files.List().
			Q(fmt.Sprintf("'%s' in parents AND mimeType = 'application/vnd.google-apps.folder' AND trashed = false", courseID)).
			Fields("nextPageToken, files(id, name)").
			OrderBy("name").
			PageSize(100)
		if pageToken != "" {
			q = q.PageToken(pageToken)
		}

		res, err := q.Do()
		if err != nil {
			return nil, fmt.Errorf("failed to list sections: %w", err)
		}

		for _, f := range res.Files {
			sections = append(sections, domain.Section{
				ID:       f.Id,
				Name:     f.Name,
				CourseID: courseID,
			})
		}

		pageToken = res.NextPageToken
		if pageToken == "" {
			break
		}
	}

	// Always check if there are videos directly in the course folder.
	// If so, prepend a virtual "All Lessons" section so they're accessible.
	hasVideos, err := d.folderHasVideos(ctx, srv, courseID)
	if err != nil {
		return nil, err
	}
	if hasVideos {
		allLessons := domain.Section{
			ID:       courseID,
			Name:     "All Lessons",
			CourseID: courseID,
		}
		sections = append([]domain.Section{allLessons}, sections...)
	}

	_ = d.cache.Set(ctx, key, sections)

	return sections, nil
}

// folderHasVideos checks if a folder contains at least one video file.
func (d *Drive) folderHasVideos(ctx context.Context, srv *drive.Service, folderID string) (bool, error) {
	res, err := srv.Files.List().
		Q(fmt.Sprintf("'%s' in parents AND mimeType contains 'video/' AND trashed = false", folderID)).
		Fields("files(id)").
		PageSize(1).
		Do()
	if err != nil {
		return false, fmt.Errorf("check for videos in folder %q: %w", folderID, err)
	}
	return len(res.Files) > 0, nil
}

// ListLessons returns the video files inside a section folder (= lessons).
func (d *Drive) ListLessons(ctx context.Context, accessToken, accountID, sectionID string) ([]domain.Lesson, error) {
	key := lessonsCacheKey(accountID, sectionID)

	if cached, err := d.cache.Get(ctx, key); err == nil && cached != nil {
		var lessons []domain.Lesson
		if json.Unmarshal(cached, &lessons) == nil {
			return lessons, nil
		}
	}

	srv, err := d.driveService(ctx, accessToken)
	if err != nil {
		return nil, err
	}

	var lessons []domain.Lesson
	pageToken := ""
	for {
		q := srv.Files.List().
			Q(fmt.Sprintf("'%s' in parents AND mimeType contains 'video/' AND trashed = false", sectionID)).
			Fields("nextPageToken, files(id, name, mimeType)").
			OrderBy("name").
			PageSize(100)
		if pageToken != "" {
			q = q.PageToken(pageToken)
		}

		res, err := q.Do()
		if err != nil {
			return nil, fmt.Errorf("failed to list lessons: %w", err)
		}

		for _, f := range res.Files {
			if !strings.HasPrefix(f.MimeType, "video/") {
				continue
			}
			lessons = append(lessons, domain.Lesson{
				ID:        f.Id,
				Name:      f.Name,
				SectionID: sectionID,
				MimeType:  f.MimeType,
				EmbedURL:  EmbedURL(f.Id),
			})
		}

		pageToken = res.NextPageToken
		if pageToken == "" {
			break
		}
	}

	_ = d.cache.Set(ctx, key, lessons)

	return lessons, nil
}

// EmbedURL returns the Google Drive embed URL for a file.
func EmbedURL(fileID string) string {
	return fmt.Sprintf("https://drive.google.com/file/d/%s", fileID)
}
