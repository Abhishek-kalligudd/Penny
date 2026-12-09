package repository

import (
	"context"
	"database/sql"
	"fmt"

	"penny/internal/model"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) Summary(ctx context.Context, userID, fromDate, toDate string) (incomePaise int64, expensePaise int64, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(CASE WHEN type = 'income' THEN amount_paise ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN type = 'expense' THEN amount_paise ELSE 0 END), 0)
		 FROM transactions
		 WHERE user_id = ? AND occurred_on >= ? AND occurred_on <= ?`,
		userID, fromDate, toDate,
	).Scan(&incomePaise, &expensePaise)
	if err != nil {
		return 0, 0, fmt.Errorf("query summary report: %w", err)
	}
	return incomePaise, expensePaise, nil
}

func (r *ReportRepository) SpendingByCategory(ctx context.Context, userID, fromDate, toDate string) ([]model.CategorySpendingItem, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT c.id, c.name, c.color, COALESCE(SUM(t.amount_paise), 0) AS total_paise
		 FROM transactions t
		 JOIN categories c ON c.id = t.category_id
		 WHERE t.user_id = ? AND t.type = 'expense' AND t.occurred_on >= ? AND t.occurred_on <= ?
		 GROUP BY c.id, c.name, c.color
		 ORDER BY total_paise DESC, c.name ASC`,
		userID, fromDate, toDate,
	)
	if err != nil {
		return nil, fmt.Errorf("query spending by category: %w", err)
	}
	defer rows.Close()

	items := make([]model.CategorySpendingItem, 0)
	for rows.Next() {
		var item model.CategorySpendingItem
		if err := rows.Scan(&item.CategoryID, &item.CategoryName, &item.CategoryColor, &item.AmountPaise); err != nil {
			return nil, fmt.Errorf("scan spending by category: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate spending by category: %w", err)
	}
	return items, nil
}

func (r *ReportRepository) MonthlyTotals(ctx context.Context, userID, fromDate, toDate string) (map[string]model.MonthlyTrendItem, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT substr(occurred_on, 1, 7) AS ym,
		        COALESCE(SUM(CASE WHEN type = 'income' THEN amount_paise ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN type = 'expense' THEN amount_paise ELSE 0 END), 0)
		 FROM transactions
		 WHERE user_id = ? AND occurred_on >= ? AND occurred_on <= ?
		 GROUP BY ym
		 ORDER BY ym ASC`,
		userID, fromDate, toDate,
	)
	if err != nil {
		return nil, fmt.Errorf("query monthly totals: %w", err)
	}
	defer rows.Close()

	byMonth := make(map[string]model.MonthlyTrendItem)
	for rows.Next() {
		var item model.MonthlyTrendItem
		if err := rows.Scan(&item.Month, &item.IncomePaise, &item.ExpensePaise); err != nil {
			return nil, fmt.Errorf("scan monthly total: %w", err)
		}
		byMonth[item.Month] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monthly totals: %w", err)
	}
	return byMonth, nil
}

func (r *ReportRepository) DailySpending(ctx context.Context, userID, fromDate, toDate string) (map[string]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT occurred_on, COALESCE(SUM(amount_paise), 0)
		 FROM transactions
		 WHERE user_id = ? AND type = 'expense' AND occurred_on >= ? AND occurred_on <= ?
		 GROUP BY occurred_on
		 ORDER BY occurred_on ASC`,
		userID, fromDate, toDate,
	)
	if err != nil {
		return nil, fmt.Errorf("query daily spending: %w", err)
	}
	defer rows.Close()

	byDay := make(map[string]int64)
	for rows.Next() {
		var day string
		var total int64
		if err := rows.Scan(&day, &total); err != nil {
			return nil, fmt.Errorf("scan daily spending: %w", err)
		}
		byDay[day] = total
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily spending: %w", err)
	}
	return byDay, nil
}

func (r *ReportRepository) TopExpenses(ctx context.Context, userID, fromDate, toDate string, limit int) ([]model.Transaction, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.user_id, t.category_id, c.name, c.color, t.type, t.amount_paise, t.occurred_on, t.note, t.created_at
		 FROM transactions t
		 JOIN categories c ON c.id = t.category_id
		 WHERE t.user_id = ? AND t.type = 'expense' AND t.occurred_on >= ? AND t.occurred_on <= ?
		 ORDER BY t.amount_paise DESC, t.occurred_on DESC, t.id DESC
		 LIMIT ?`,
		userID, fromDate, toDate, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query top expenses: %w", err)
	}
	defer rows.Close()

	items := make([]model.Transaction, 0)
	for rows.Next() {
		item, err := scanTransaction(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate top expenses: %w", err)
	}
	return items, nil
}
