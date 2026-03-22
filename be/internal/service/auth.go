package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/api/idtoken"
)

// GoogleClaims represents the verified claims from a Google ID token.
type GoogleClaims struct {
	Subject   string // Google user ID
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

// VerifyGoogleToken validates a Google ID token and returns the claims.
func (a *Auth) VerifyGoogleToken(ctx context.Context, idToken string) (*GoogleClaims, error) {
	payload, err := idtoken.Validate(ctx, idToken, a.googleClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid google id token: %w", err)
	}

	claims := &GoogleClaims{
		Subject: payload.Subject,
	}

	if email, ok := payload.Claims["email"].(string); ok {
		claims.Email = email
	}
	if name, ok := payload.Claims["name"].(string); ok {
		claims.Name = name
	}
	if picture, ok := payload.Claims["picture"].(string); ok {
		claims.AvatarURL = picture
	}

	return claims, nil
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
