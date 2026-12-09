package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type BudgetRepository struct {
	db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

type BudgetRow struct {
	ID            string
	UserID        string
	CategoryID    string
	CategoryName  string
	CategoryColor string
	Month         string
	LimitPaise    int64
	SpentPaise    int64
	CreatedAt     time.Time
}

func (r *BudgetRepository) Upsert(ctx context.Context, id, userID, categoryID, month string, limitPaise int64, now time.Time) (string, error) {
	var returnedID string
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO budgets (id, user_id, category_id, month, limit_paise, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, category_id, month) DO UPDATE SET limit_paise = excluded.limit_paise
		 RETURNING id`,
		id, userID, categoryID, month, limitPaise, now.UTC().Format(time.RFC3339Nano),
	).Scan(&returnedID)
	if err != nil {
		return "", fmt.Errorf("upsert budget: %w", err)
	}
	return returnedID, nil
}

func (r *BudgetRepository) ListByMonth(ctx context.Context, userID, month, fromDate, toDate string) ([]BudgetRow, error) {
	// Single aggregate query across all budgets for the month (no N+1 queries).
	rows, err := r.db.QueryContext(ctx,
		`SELECT b.id, b.user_id, b.category_id, c.name, c.color, b.month, b.limit_paise, b.created_at,
		        COALESCE(SUM(t.amount_paise), 0) AS spent_paise
		 FROM budgets b
		 JOIN categories c ON c.id = b.category_id
		 LEFT JOIN transactions t
		   ON t.user_id = b.user_id
		  AND t.category_id = b.category_id
		  AND t.type = 'expense'
		  AND t.occurred_on >= ?
		  AND t.occurred_on <= ?
		 WHERE b.user_id = ? AND b.month = ?
		 GROUP BY b.id, b.user_id, b.category_id, c.name, c.color, b.month, b.limit_paise, b.created_at
		 ORDER BY c.name ASC`,
		fromDate, toDate, userID, month,
	)
	if err != nil {
		return nil, fmt.Errorf("list budgets: %w", err)
	}
	defer rows.Close()

	items := make([]BudgetRow, 0)
	for rows.Next() {
		var row BudgetRow
		var createdRaw string
		if err := rows.Scan(
			&row.ID, &row.UserID, &row.CategoryID, &row.CategoryName, &row.CategoryColor,
			&row.Month, &row.LimitPaise, &createdRaw, &row.SpentPaise,
		); err != nil {
			return nil, fmt.Errorf("scan budget: %w", err)
		}
		t, err := time.Parse(time.RFC3339Nano, createdRaw)
		if err != nil {
			return nil, fmt.Errorf("parse budget created_at: %w", err)
		}
		row.CreatedAt = t
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate budgets: %w", err)
	}
	return items, nil
}

func (r *BudgetRepository) GetByIDWithSpent(ctx context.Context, userID, id, fromDate, toDate string) (BudgetRow, error) {
	var row BudgetRow
	var createdRaw string
	err := r.db.QueryRowContext(ctx,
		`SELECT b.id, b.user_id, b.category_id, c.name, c.color, b.month, b.limit_paise, b.created_at,
		        COALESCE(SUM(t.amount_paise), 0) AS spent_paise
		 FROM budgets b
		 JOIN categories c ON c.id = b.category_id
		 LEFT JOIN transactions t
		   ON t.user_id = b.user_id
		  AND t.category_id = b.category_id
		  AND t.type = 'expense'
		  AND t.occurred_on >= ?
		  AND t.occurred_on <= ?
		 WHERE b.id = ? AND b.user_id = ?
		 GROUP BY b.id, b.user_id, b.category_id, c.name, c.color, b.month, b.limit_paise, b.created_at`,
		fromDate, toDate, id, userID,
	).Scan(
		&row.ID, &row.UserID, &row.CategoryID, &row.CategoryName, &row.CategoryColor,
		&row.Month, &row.LimitPaise, &createdRaw, &row.SpentPaise,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BudgetRow{}, ErrNotFound
		}
		return BudgetRow{}, fmt.Errorf("get budget: %w", err)
	}
	t, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		return BudgetRow{}, fmt.Errorf("parse budget created_at: %w", err)
	}
	row.CreatedAt = t
	return row, nil
}

func (r *BudgetRepository) Delete(ctx context.Context, userID, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM budgets WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete budget: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
