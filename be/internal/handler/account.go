package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/repository"
)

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
