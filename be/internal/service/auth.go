package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const googleUserInfoURL = "https://www.googleapis.com/oauth2/v3/userinfo"

// GoogleClaims represents the verified claims from Google.
type GoogleClaims struct {
	Subject   string // Google user ID ("sub")
	Email     string
	Name      string
	AvatarURL string
}

// Auth handles Google token verification and app JWT operations.
type Auth struct {
	googleClientID string
	jwtSecret      []byte
	jwtExpiry      time.Duration
}

// NewAuth creates a new Auth service.
func NewAuth(googleClientID, jwtSecret string, jwtExpiry time.Duration) *Auth {
	return &Auth{
		googleClientID: googleClientID,
		jwtSecret:      []byte(jwtSecret),
		jwtExpiry:      jwtExpiry,
	}
}

// googleUserInfoResponse is the JSON from Google's userinfo endpoint.
type googleUserInfoResponse struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// VerifyGoogleToken validates a Google access token by calling the userinfo endpoint.
// This works with both ID tokens and access tokens from the GIS token client.
func (a *Auth) VerifyGoogleToken(ctx context.Context, accessToken string) (*GoogleClaims, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create userinfo request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call google userinfo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo returned status %d", resp.StatusCode)
	}

	var info googleUserInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("decode google userinfo: %w", err)
	}

	if info.Sub == "" || info.Email == "" {
		return nil, fmt.Errorf("google userinfo missing sub or email")
	}

	return &GoogleClaims{
		Subject:   info.Sub,
		Email:     info.Email,
		Name:      info.Name,
		AvatarURL: info.Picture,
	}, nil
}

// AppClaims are the claims embedded in the app's JWT.
type AppClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// MintJWT creates a new app JWT for the given user.
func (a *Auth) MintJWT(userID, email string) (string, error) {
	now := time.Now()
	claims := AppClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(a.jwtExpiry)),
			Issuer:    "coursevault",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.jwtSecret)
}

// ValidateJWT parses and validates an app JWT, returning the claims.
func (a *Auth) ValidateJWT(tokenString string) (*AppClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AppClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return a.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AppClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	return claims, nil
}
