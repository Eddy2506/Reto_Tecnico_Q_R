package service

import (
	"errors"
	"time"

	"github.com/eddy/matrix-pipeline/go-api/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	secret   []byte
	issuer   string
	ttl      time.Duration
	username string
	password string
}

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewAuthService(cfg config.Config) *AuthService {
	return &AuthService{
		secret:   []byte(cfg.JWTSecret),
		issuer:   cfg.JWTIssuer,
		ttl:      cfg.JWTTTL,
		username: cfg.AuthUsername,
		password: cfg.AuthPassword,
	}
}

func (s *AuthService) IssueToken(username, password string) (token string, expiresIn int64, err error) {
	if username != s.username || password != s.password {
		return "", 0, ErrInvalidCredentials
	}

	now := time.Now()
	exp := now.Add(s.ttl)
	claims := Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    s.issuer,
			Subject:   username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(s.secret)
	if err != nil {
		return "", 0, err
	}
	return signed, int64(s.ttl.Seconds()), nil
}
