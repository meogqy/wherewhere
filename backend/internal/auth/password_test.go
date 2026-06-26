package auth_test

import (
	"testing"

	"github.com/wherewhere/backend/internal/auth"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := auth.NormalizeEmail("  User@Example.COM ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "user@example.com" {
		t.Fatalf("got %q", got)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := auth.ValidatePassword("short1"); err == nil {
		t.Fatal("expected weak password")
	}
	if err := auth.ValidatePassword("abcdefgh"); err == nil {
		t.Fatal("expected missing digit")
	}
	if err := auth.ValidatePassword("12345678"); err == nil {
		t.Fatal("expected missing letter")
	}
	if err := auth.ValidatePassword("password1"); err != nil {
		t.Fatalf("expected valid password: %v", err)
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := auth.HashPassword("password1")
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.CheckPassword(hash, "password1"); err != nil {
		t.Fatal(err)
	}
	if err := auth.CheckPassword(hash, "wrongpass1"); err == nil {
		t.Fatal("expected mismatch")
	}
}
