package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/supabase-community/gotrue-go/types"
	"github.com/supabase-community/supabase-go"
)

// Service — авторизация через Supabase (GoTrue).
// Регистрация, вход и проверка JWT делаются на стороне Supabase.
type Service struct {
	client *supabase.Client
}

// NewService создаёт сервис авторизации, привязанный к Supabase.
// client обычно получают из internal/supabase.NewClient() или NewAdminClient().
func NewService(client *supabase.Client) *Service {
	return &Service{client: client}
}

// Register регистрирует пользователя в Supabase Auth (email + пароль).
// Если в проекте выключен "Auto Confirm", пользователю придёт письмо для подтверждения.
func (s *Service) Register(ctx context.Context, email, password string) error {
	if err := validateEmail(email); err != nil {
		return err
	}
	if err := validatePassword(password); err != nil {
		return err
	}

	req := types.SignupRequest{
		Email:    strings.TrimSpace(email),
		Password: password,
	}

	_, err := s.client.Auth.Signup(req)
	if err != nil {
		// Supabase/GoTrue возвращают ошибки типа "User already registered"
		return err
	}

	return nil
}

// Login выполняет вход через Supabase и возвращает сессию (access token, refresh token, ID пользователя, email).
// Токены потом передают в заголовке Authorization: Bearer <access_token>.
func (s *Service) Login(ctx context.Context, email, password string) (accessToken, refreshToken, userID, userEmail string, err error) {
	if err := validateEmail(email); err != nil {
		return "", "", "", "", err
	}
	if password == "" {
		return "", "", "", "", errors.New("password is required")
	}

	session, err := s.client.SignInWithEmailPassword(strings.TrimSpace(email), password)
	if err != nil {
		return "", "", "", "", err
	}

	return session.AccessToken, session.RefreshToken, session.User.ID.String(), session.User.Email, nil
}

// ValidateToken проверяет access token и возвращает ID пользователя.
// Использует Supabase: запрос GET /user с этим токеном.
func (s *Service) ValidateToken(ctx context.Context, accessToken string) (userID string, err error) {
	if accessToken == "" {
		return "", errors.New("token is required")
	}

	authed := s.client.Auth.WithToken(accessToken)
	userResp, err := authed.GetUser()
	if err != nil {
		return "", err
	}
	if userResp == nil {
		return "", errors.New("invalid token or user not found")
	}

	return userResp.ID.String(), nil
}

// RefreshSession обновляет сессию по refresh token (например, когда access token истёк).
func (s *Service) RefreshSession(ctx context.Context, refreshToken string) (accessToken, refreshTokenNew, userID string, err error) {
	if refreshToken == "" {
		return "", "", "", errors.New("refresh token is required")
	}

	session, err := s.client.RefreshToken(refreshToken)
	if err != nil {
		return "", "", "", err
	}

	return session.AccessToken, session.RefreshToken, session.User.ID.String(), nil
}

func validateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}
	email = strings.TrimSpace(email)
	match, _ := regexp.MatchString(`^[^@]+@[^@]+\.[^@]+$`, email)
	if !match {
		return errors.New("invalid email format")
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}
