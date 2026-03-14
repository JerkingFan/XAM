package auth

import (
	"context"
	"testing"
)

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  bool // true = no error
	}{
		{"empty", "", false},
		{"no at", "user", false},
		{"no dot", "user@host", false},
		{"valid", "a@b.c", true},
		{"valid long", "user@example.com", true},
		{"trimmed", "  u@x.y  ", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEmail(tt.email)
			if (err == nil) != tt.want {
				t.Errorf("validateEmail(%q): err=%v, want err==nil=%v", tt.email, err, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		pass string
		ok   bool
	}{
		{"", false},
		{"12345", false},
		{"123456", true},
		{"longpassword", true},
	}
	for _, tt := range tests {
		err := validatePassword(tt.pass)
		if (err == nil) != tt.ok {
			t.Errorf("validatePassword(%q): err=%v", tt.pass, err)
		}
	}
}

func TestService_Register_Validation(t *testing.T) {
	// Service с nil client — до вызова client.Auth.Signup не дойдём при невалидных данных
	svc := NewService(nil)
	ctx := context.Background()

	if err := svc.Register(ctx, "", "password"); err == nil {
		t.Error("empty email should error")
	}
	if err := svc.Register(ctx, "bad", "password"); err == nil {
		t.Error("invalid email should error")
	}
	if err := svc.Register(ctx, "a@b.c", "12345"); err == nil {
		t.Error("short password should error")
	}
}

func TestService_Login_Validation(t *testing.T) {
	svc := NewService(nil)
	ctx := context.Background()

	_, _, _, _, err := svc.Login(ctx, "", "pass")
	if err == nil {
		t.Error("empty email should error")
	}
	_, _, _, _, err = svc.Login(ctx, "a@b.c", "")
	if err == nil {
		t.Error("empty password should error")
	}
}

func TestService_ValidateToken_Empty(t *testing.T) {
	svc := NewService(nil)
	ctx := context.Background()
	_, err := svc.ValidateToken(ctx, "")
	if err == nil {
		t.Error("empty token should error")
	}
}

func TestService_RefreshSession_Empty(t *testing.T) {
	svc := NewService(nil)
	ctx := context.Background()
	_, _, _, err := svc.RefreshSession(ctx, "")
	if err == nil {
		t.Error("empty refresh token should error")
	}
}
