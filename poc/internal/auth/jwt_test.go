package auth_test

import (
	"testing"
	"time"

	"recruit-saas-poc/internal/auth"
)

func TestIssueAndParse(t *testing.T) {
	token, err := auth.Issue(2, 9, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := auth.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.TenantID != 2 || claims.UserID != 9 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestRejectExpired(t *testing.T) {
	token, err := auth.Issue(2, 9, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = auth.Parse(token); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}
