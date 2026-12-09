package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"penny/internal/model"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict")
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateUserWithDefaultCategories(ctx context.Context, user model.User, categories []model.Category) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO users (id, email, name, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		user.ID, user.Email, user.Name, user.PasswordHash, user.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		if IsUniqueConstraintError(err) {
			return ErrAlreadyExists
		}
		return fmt.Errorf("insert user: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO categories (id, user_id, name, type, color, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return fmt.Errorf("prepare category insert: %w", err)
	}
	defer stmt.Close()

	for _, c := range categories {
		if _, err := stmt.ExecContext(ctx,
			c.ID, c.UserID, c.Name, string(c.Type), c.Color, c.CreatedAt.UTC().Format(time.RFC3339Nano),
		); err != nil {
			return fmt.Errorf("insert default category %q: %w", c.Name, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var u model.User
	var createdAtRaw string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, name, password_hash, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &createdAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrNotFound
		}
		return model.User{}, fmt.Errorf("query user by email: %w", err)
	}
	t, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return model.User{}, fmt.Errorf("parse user created_at: %w", err)
	}
	u.CreatedAt = t
	return u, nil
}

func (r *AuthRepository) GetUserByID(ctx context.Context, id string) (model.User, error) {
	var u model.User
	var createdAtRaw string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, name, password_hash, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &createdAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrNotFound
		}
		return model.User{}, fmt.Errorf("query user by id: %w", err)
	}
	t, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return model.User{}, fmt.Errorf("parse user created_at: %w", err)
	}
	u.CreatedAt = t
	return u, nil
}

func (r *AuthRepository) SaveRefreshToken(ctx context.Context, rt model.RefreshToken) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, revoked_at, created_at) VALUES (?, ?, ?, ?, NULL, ?)`,
		rt.ID, rt.UserID, rt.TokenHash, rt.ExpiresAt.UTC().Format(time.RFC3339Nano), rt.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
	}
	return nil
}

func (r *AuthRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (model.RefreshToken, error) {
	var rt model.RefreshToken
	var expiresRaw, createdRaw string
	var revokedRaw sql.NullString

	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, token_hash, expires_at, revoked_at, created_at FROM refresh_tokens WHERE token_hash = ?`,
		tokenHash,
	).Scan(&rt.ID, &rt.UserID, &rt.TokenHash, &expiresRaw, &revokedRaw, &createdRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.RefreshToken{}, ErrNotFound
		}
		return model.RefreshToken{}, fmt.Errorf("query refresh token: %w", err)
	}

	rt.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiresRaw)
	if err != nil {
		return model.RefreshToken{}, fmt.Errorf("parse expires_at: %w", err)
	}
	rt.CreatedAt, err = time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		return model.RefreshToken{}, fmt.Errorf("parse created_at: %w", err)
	}
	if revokedRaw.Valid {
		t, err := time.Parse(time.RFC3339Nano, revokedRaw.String)
		if err != nil {
			return model.RefreshToken{}, fmt.Errorf("parse revoked_at: %w", err)
		}
		rt.RevokedAt = &t
	}
	return rt, nil
}

func (r *AuthRepository) RotateRefreshToken(ctx context.Context, oldID string, revokedAt time.Time, next model.RefreshToken) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin rotate tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`,
		revokedAt.UTC().Format(time.RFC3339Nano), oldID,
	)
	if err != nil {
		return fmt.Errorf("revoke old refresh token: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrConflict
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, revoked_at, created_at) VALUES (?, ?, ?, ?, NULL, ?)`,
		next.ID, next.UserID, next.TokenHash, next.ExpiresAt.UTC().Format(time.RFC3339Nano), next.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("insert rotated refresh token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rotate tx: %w", err)
	}
	return nil
}

func (r *AuthRepository) RevokeRefreshTokenByHash(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE token_hash = ? AND revoked_at IS NULL`,
		revokedAt.UTC().Format(time.RFC3339Nano), tokenHash,
	)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (r *AuthRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID string, revokedAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL`,
		revokedAt.UTC().Format(time.RFC3339Nano), userID,
	)
	if err != nil {
		return fmt.Errorf("revoke all user refresh tokens: %w", err)
	}
	return nil
}
