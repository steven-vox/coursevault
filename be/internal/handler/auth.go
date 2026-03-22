package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stevenvo/coursevault/be/internal/config"
	"github.com/stevenvo/coursevault/be/internal/repository"
	"github.com/stevenvo/coursevault/be/internal/service"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	auth *service.Auth
	repo *repository.Postgres
	cfg  *config.Config
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(auth *service.Auth, repo *repository.Postgres, cfg *config.Config) *AuthHandler {
	return &AuthHandler{auth: auth, repo: repo, cfg: cfg}
}

// GoogleAuth exchanges a Google ID token + access token for an app JWT.
// POST /api/auth/google
func (h *AuthHandler) GoogleAuth(c *gin.Context) {
	var req GoogleAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "id_token and access_token are required"})
		return
	}

	// 1. Verify the Google access token via userinfo
	claims, err := h.auth.VerifyGoogleToken(c.Request.Context(), req.AccessToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "invalid google token"})
		return
	}

	// 2. Upsert the user
	user, err := h.repo.UpsertUser(claims.Email, claims.Name, claims.AvatarURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create user"})
		return
	}

	// 3. Upsert the Google account (store access token for Drive API)
	_, err = h.repo.UpsertGoogleAccount(
		user.ID,
		claims.Subject,
		claims.Email,
		req.AccessToken,
		"", // refresh_token — not available from client-side flow
		h.cfg.TokenExpiry(),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to link google account"})
		return
	}

	// 4. Mint app JWT
	token, err := h.auth.MintJWT(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create token"})
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		Token: token,
		User: UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			AvatarURL: user.AvatarURL,
		},
	})
}
