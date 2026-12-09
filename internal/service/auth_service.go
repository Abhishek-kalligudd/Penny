package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"penny/internal/apperror"
	"penny/internal/auth"
	"penny/internal/model"
	"penny/internal/repository"
)

type AuthResult struct {
	AccessToken  string     `json:"accessToken"`
	RefreshToken string     `json:"refreshToken"`
	User         model.User `json:"user"`
}

type AuthService struct {
	repo            *repository.AuthRepository
	tokens          *auth.TokenManager
	refreshTokenTTL time.Duration
}

func NewAuthService(repo *repository.AuthRepository, tokens *auth.TokenManager, refreshTokenTTL time.Duration) *AuthService {
	return &AuthService{
		repo:            repo,
		tokens:          tokens,
		refreshTokenTTL: refreshTokenTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)

	hash, err := auth.HashPassword(password)
	if err != nil {
		return AuthResult{}, apperror.Internal(err)
	}

	now := time.Now().UTC()
	user := model.User{
		ID:           uuid.NewString(),
		Email:        email,
		Name:         name,
		PasswordHash: hash,
		CreatedAt:    now,
	}

	categories := make([]model.Category, 0, len(model.DefaultCategories))
	for _, seed := range model.DefaultCategories {
		categories = append(categories, model.Category{
			ID:        uuid.NewString(),
			UserID:    user.ID,
			Name:      seed.Name,
			Type:      seed.Type,
			Color:     seed.Color,
			CreatedAt: now,
		})
	}

	if err := s.repo.CreateUserWithDefaultCategories(ctx, user, categories); err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			return AuthResult{}, apperror.Conflict("EMAIL_EXISTS", "An account with this email already exists")
		}
		return AuthResult{}, apperror.Internal(err)
	}

	return s.issueTokens(ctx, user, now)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return AuthResult{}, apperror.Unauthorized("INVALID_CREDENTIALS", "Invalid email or password")
		}
		return AuthResult{}, apperror.Internal(err)
	}

	if err := auth.CheckPassword(user.PasswordHash, password); err != nil {
		return AuthResult{}, apperror.Unauthorized("INVALID_CREDENTIALS", "Invalid email or password")
	}

	return s.issueTokens(ctx, user, time.Now().UTC())
}

func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (AuthResult, error) {
	rawRefreshToken = strings.TrimSpace(rawRefreshToken)
	if rawRefreshToken == "" {
		return AuthResult{}, apperror.Unauthorized("INVALID_REFRESH_TOKEN", "Refresh token is required")
	}

	hash := auth.HashRefreshToken(rawRefreshToken)
	stored, err := s.repo.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return AuthResult{}, apperror.Unauthorized("INVALID_REFRESH_TOKEN", "Invalid refresh token")
		}
		return AuthResult{}, apperror.Internal(err)
	}

	now := time.Now().UTC()
	if stored.RevokedAt != nil {
		// Token reuse detected: revoke all active sessions for this user.
		_ = s.repo.RevokeAllUserRefreshTokens(ctx, stored.UserID, now)
		return AuthResult{}, apperror.Unauthorized("REFRESH_TOKEN_REUSED", "Refresh token has already been used")
	}
	if !stored.ExpiresAt.After(now) {
		return AuthResult{}, apperror.Unauthorized("REFRESH_TOKEN_EXPIRED", "Refresh token has expired")
	}

	user, err := s.repo.GetUserByID(ctx, stored.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return AuthResult{}, apperror.Unauthorized("INVALID_REFRESH_TOKEN", "User not found")
		}
		return AuthResult{}, apperror.Internal(err)
	}

	newRaw, newHash, err := auth.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, apperror.Internal(err)
	}
	next := model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: newHash,
		ExpiresAt: now.Add(s.refreshTokenTTL),
		CreatedAt: now,
	}

	if err := s.repo.RotateRefreshToken(ctx, stored.ID, now, next); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			_ = s.repo.RevokeAllUserRefreshTokens(ctx, stored.UserID, now)
			return AuthResult{}, apperror.Unauthorized("REFRESH_TOKEN_REUSED", "Refresh token has already been used")
		}
		return AuthResult{}, apperror.Internal(err)
	}

	accessToken, err := s.tokens.IssueAccessToken(user.ID, user.Email)
	if err != nil {
		return AuthResult{}, apperror.Internal(err)
	}

	return AuthResult{
		AccessToken:  accessToken,
		RefreshToken: newRaw,
		User:         user,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	rawRefreshToken = strings.TrimSpace(rawRefreshToken)
	if rawRefreshToken == "" {
		return nil
	}
	hash := auth.HashRefreshToken(rawRefreshToken)
	if err := s.repo.RevokeRefreshTokenByHash(ctx, hash, time.Now().UTC()); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *AuthService) issueTokens(ctx context.Context, user model.User, now time.Time) (AuthResult, error) {
	accessToken, err := s.tokens.IssueAccessToken(user.ID, user.Email)
	if err != nil {
		return AuthResult{}, apperror.Internal(err)
	}
	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, apperror.Internal(err)
	}
	rt := model.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: hashRefresh,
		ExpiresAt: now.Add(s.refreshTokenTTL),
		CreatedAt: now,
	}
	if err := s.repo.SaveRefreshToken(ctx, rt); err != nil {
		return AuthResult{}, apperror.Internal(err)
	}
	return AuthResult{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         user,
	}, nil
}
