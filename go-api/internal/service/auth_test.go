package service

import (
	"testing"
	"time"

	"github.com/eddy/matrix-pipeline/go-api/internal/config"
)

func TestIssueTokenSuccess(t *testing.T) {
	svc := NewAuthService(config.Config{
		JWTSecret:    "test-secret",
		JWTIssuer:    "test-issuer",
		JWTTTL:       time.Minute,
		AuthUsername: "demo",
		AuthPassword: "demo1234",
	})

	token, expiresIn, err := svc.IssueToken("demo", "demo1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" || expiresIn != 60 {
		t.Fatalf("unexpected token response: %q %d", token, expiresIn)
	}
}

func TestIssueTokenInvalid(t *testing.T) {
	svc := NewAuthService(config.Config{
		JWTSecret:    "test-secret",
		JWTIssuer:    "test-issuer",
		JWTTTL:       time.Minute,
		AuthUsername: "demo",
		AuthPassword: "demo1234",
	})

	_, _, err := svc.IssueToken("demo", "wrong")
	if err == nil {
		t.Fatal("expected invalid credentials")
	}
}
