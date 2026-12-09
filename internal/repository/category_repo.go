package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"penny/internal/model"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) ListByUser(ctx context.Context, userID, catType string) ([]model.Category, error) {
	query := `SELECT id, user_id, name, type, color, created_at FROM categories WHERE user_id = ?`
	args := []any{userID}
	if catType != "" {
		query += ` AND type = ?`
		args = append(args, catType)
	}
	query += ` ORDER BY type ASC, name ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	items := []model.Category{}
	for rows.Next() {
		var c model.Category
		var typ, createdRaw string
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &typ, &c.Color, &createdRaw); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		c.Type = model.CategoryType(typ)
		t, err := time.Parse(time.RFC3339Nano, createdRaw)
		if err != nil {
			return nil, fmt.Errorf("parse category created_at: %w", err)
		}
		c.CreatedAt = t
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}
	return items, nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, userID, id string) (model.Category, error) {
	var c model.Category
	var typ, createdRaw string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, name, type, color, created_at FROM categories WHERE id = ? AND user_id = ?`,
		id, userID,
	).Scan(&c.ID, &c.UserID, &c.Name, &typ, &c.Color, &createdRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Category{}, ErrNotFound
		}
		return model.Category{}, fmt.Errorf("get category: %w", err)
	}
	c.Type = model.CategoryType(typ)
	t, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		return model.Category{}, fmt.Errorf("parse category created_at: %w", err)
	}
	c.CreatedAt = t
	return c, nil
}

func (r *CategoryRepository) Create(ctx context.Context, c model.Category) (model.Category, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO categories (id, user_id, name, type, color, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.ID, c.UserID, c.Name, string(c.Type), c.Color, c.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		if IsUniqueConstraintError(err) {
			return model.Category{}, ErrAlreadyExists
		}
		return model.Category{}, fmt.Errorf("insert category: %w", err)
	}
	return c, nil
}

func (r *CategoryRepository) Rename(ctx context.Context, userID, id, name string) (model.Category, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE categories SET name = ? WHERE id = ? AND user_id = ?`,
		name, id, userID,
	)
	if err != nil {
		if IsUniqueConstraintError(err) {
			return model.Category{}, ErrAlreadyExists
		}
		return model.Category{}, fmt.Errorf("rename category: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return model.Category{}, fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return model.Category{}, ErrNotFound
	}
	return r.GetByID(ctx, userID, id)
}

func (r *CategoryRepository) Delete(ctx context.Context, userID, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete category tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM categories WHERE id = ? AND user_id = ?`, id, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("check category ownership: %w", err)
	}

	var txCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE user_id = ? AND category_id = ?`, userID, id).Scan(&txCount); err != nil {
		return fmt.Errorf("count category transactions: %w", err)
	}
	if txCount > 0 {
		return ErrConflict
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM budgets WHERE user_id = ? AND category_id = ?`, userID, id); err != nil {
		return fmt.Errorf("delete category budgets: %w", err)
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		if IsForeignKeyConstraintError(err) {
			return ErrConflict
		}
		return fmt.Errorf("delete category: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete category tx: %w", err)
	}
	return nil
}
