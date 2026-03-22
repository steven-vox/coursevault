package handler

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/repository"
)

// StreamHandler handles video streaming from Google Drive.
type StreamHandler struct {
	repo *repository.Postgres
}

// NewStreamHandler creates a new StreamHandler.
func NewStreamHandler(repo *repository.Postgres) *StreamHandler {
	return &StreamHandler{repo: repo}
}

// Stream proxies a Google Drive file to the client as a video stream.
// GET /api/stream/:fileId?account_id=...
func (h *StreamHandler) Stream(c *gin.Context) {
	userID := c.GetString("userID")
	fileID := c.Param("fileId")
	accountID := c.Query("account_id")
	if accountID == "" || fileID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "account_id and fileId are required"})
		return
	}

	account, err := h.repo.FindAccountByID(userID, accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "account not found"})
		return
	}

	// Build the Google Drive download URL
	driveURL := fmt.Sprintf("https://www.googleapis.com/drive/v3/files/%s?alt=media", fileID)

	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, driveURL, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create request"})
		return
	}
	req.Header.Set("Authorization", "Bearer "+account.AccessToken)

	// Forward Range header for seeking support
	if rangeHeader := c.GetHeader("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "failed to fetch from drive"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		c.JSON(resp.StatusCode, ErrorResponse{Error: fmt.Sprintf("drive returned status %d", resp.StatusCode)})
		return
	}

	// Forward relevant headers
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		c.Header("Content-Type", ct)
	}
	if cl := resp.Header.Get("Content-Length"); cl != "" {
		c.Header("Content-Length", cl)
	}
	if cr := resp.Header.Get("Content-Range"); cr != "" {
		c.Header("Content-Range", cr)
	}
	c.Header("Accept-Ranges", "bytes")

	c.Status(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
}
