package utils

import (
	"errors"
	"time"

	"golang-gin-api/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Claims represents the JWT claims
type Claims struct {
	UserID   primitive.ObjectID `json:"user_id"`
	Username string             `json:"username"`
	Email    string             `json:"email"`
	Role     string             `json:"role"`
	jwt.RegisteredClaims
}

// JWTManager handles JWT operations
type JWTManager struct {
	secretKey                string
	accessTokenDuration      time.Duration
	refreshTokenDuration     time.Duration
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(cfg *config.Config) *JWTManager {
	return &JWTManager{
		secretKey:                cfg.JWT.Secret,
		accessTokenDuration:      time.Duration(cfg.JWT.ExpirationHours) * time.Hour,
		refreshTokenDuration:     time.Duration(cfg.JWT.RefreshExpirationHours) * time.Hour,
	}
}

// GenerateAccessToken generates a new access token
func (manager *JWTManager) GenerateAccessToken(userID primitive.ObjectID, username, email, role string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(manager.accessTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "golang-gin-api",
			Subject:   userID.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(manager.secretKey))
}

// GenerateRefreshToken generates a new refresh token
func (manager *JWTManager) GenerateRefreshToken(userID primitive.ObjectID, username, email, role string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(manager.refreshTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "golang-gin-api",
			Subject:   userID.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(manager.secretKey))
}

// ValidateToken validates a JWT token and returns the claims
func (manager *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(manager.secretKey), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// RefreshAccessToken generates a new access token from a refresh token
func (manager *JWTManager) RefreshAccessToken(refreshToken string) (string, error) {
	claims, err := manager.ValidateToken(refreshToken)
	if err != nil {
		return "", err
	}

	// Check if the token is a refresh token (has longer expiration)
	if claims.ExpiresAt.Time.Sub(time.Now()) < manager.accessTokenDuration {
		return "", errors.New("invalid refresh token")
	}

	return manager.GenerateAccessToken(claims.UserID, claims.Username, claims.Email, claims.Role)
}

// GetTokenDuration returns the access token duration in seconds
func (manager *JWTManager) GetTokenDuration() int {
	return int(manager.accessTokenDuration.Seconds())
}
