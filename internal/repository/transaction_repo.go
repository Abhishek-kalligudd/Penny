package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"penny/internal/model"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, txItem model.Transaction) (model.Transaction, error) {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO transactions (id, user_id, category_id, type, amount_paise, occurred_on, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		txItem.ID,
		txItem.UserID,
		txItem.CategoryID,
		string(txItem.Type),
		txItem.AmountPaise,
		txItem.OccurredOn,
		txItem.Note,
		txItem.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}
	return r.GetByID(ctx, txItem.UserID, txItem.ID)
}

func (r *TransactionRepository) GetByID(ctx context.Context, userID, id string) (model.Transaction, error) {
	var t model.Transaction
	var typ, createdRaw string
	err := r.db.QueryRowContext(ctx,
		`SELECT t.id, t.user_id, t.category_id, c.name, c.color, t.type, t.amount_paise, t.occurred_on, t.note, t.created_at
		 FROM transactions t
		 JOIN categories c ON c.id = t.category_id
		 WHERE t.id = ? AND t.user_id = ?`,
		id, userID,
	).Scan(&t.ID, &t.UserID, &t.CategoryID, &t.CategoryName, &t.CategoryColor, &typ, &t.AmountPaise, &t.OccurredOn, &t.Note, &createdRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Transaction{}, ErrNotFound
		}
		return model.Transaction{}, fmt.Errorf("get transaction: %w", err)
	}
	t.Type = model.CategoryType(typ)
	parsed, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("parse transaction created_at: %w", err)
	}
	t.CreatedAt = parsed
	return t, nil
}

func (r *TransactionRepository) Update(ctx context.Context, txItem model.Transaction) (model.Transaction, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE transactions
		 SET category_id = ?, type = ?, amount_paise = ?, occurred_on = ?, note = ?
		 WHERE id = ? AND user_id = ?`,
		txItem.CategoryID,
		string(txItem.Type),
		txItem.AmountPaise,
		txItem.OccurredOn,
		txItem.Note,
		txItem.ID,
		txItem.UserID,
	)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("update transaction: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return model.Transaction{}, fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return model.Transaction{}, ErrNotFound
	}
	return r.GetByID(ctx, txItem.UserID, txItem.ID)
}

func (r *TransactionRepository) Delete(ctx context.Context, userID, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM transactions WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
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

func (r *TransactionRepository) List(ctx context.Context, filter model.TransactionFilter) ([]model.Transaction, int, error) {
	whereSQL, args := buildTransactionWhere(filter)

	countQuery := `SELECT COUNT(*) FROM transactions t WHERE ` + whereSQL
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transactions: %w", err)
	}

	orderCol := "t.occurred_on"
	if filter.SortBy == "amount" {
		orderCol = "t.amount_paise"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	offset := (filter.Page - 1) * filter.Size
	listQuery := fmt.Sprintf(
		`SELECT t.id, t.user_id, t.category_id, c.name, c.color, t.type, t.amount_paise, t.occurred_on, t.note, t.created_at
		 FROM transactions t
		 JOIN categories c ON c.id = t.category_id
		 WHERE %s
		 ORDER BY %s %s, t.created_at DESC, t.id DESC
		 LIMIT ? OFFSET ?`,
		whereSQL, orderCol, orderDir,
	)
	listArgs := append(append([]any{}, args...), filter.Size, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	items := []model.Transaction{}
	for rows.Next() {
		item, err := scanTransaction(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate transactions: %w", err)
	}
	return items, total, nil
}

// ListAllForExport streams rows matching the same filters without pagination.
func (r *TransactionRepository) ListAllForExport(ctx context.Context, filter model.TransactionFilter) (*sql.Rows, error) {
	whereSQL, args := buildTransactionWhere(filter)

	orderCol := "t.occurred_on"
	if filter.SortBy == "amount" {
		orderCol = "t.amount_paise"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	query := fmt.Sprintf(
		`SELECT t.occurred_on, t.type, c.name, t.amount_paise, t.note
		 FROM transactions t
		 JOIN categories c ON c.id = t.category_id
		 WHERE %s
		 ORDER BY %s %s, t.created_at DESC, t.id DESC`,
		whereSQL, orderCol, orderDir,
	)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query transactions for export: %w", err)
	}
	return rows, nil
}

func buildTransactionWhere(filter model.TransactionFilter) (string, []any) {
	clauses := []string{"t.user_id = ?"}
	args := []any{filter.UserID}

	if filter.Type != "" {
		clauses = append(clauses, "t.type = ?")
		args = append(args, filter.Type)
	}
	if filter.CategoryID != "" {
		clauses = append(clauses, "t.category_id = ?")
		args = append(args, filter.CategoryID)
	}
	if filter.From != "" {
		clauses = append(clauses, "t.occurred_on >= ?")
		args = append(args, filter.From)
	}
	if filter.To != "" {
		clauses = append(clauses, "t.occurred_on <= ?")
		args = append(args, filter.To)
	}
	if filter.Search != "" {
		clauses = append(clauses, `LOWER(t.note) LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(strings.ToLower(filter.Search))+"%")
	}

	return strings.Join(clauses, " AND "), args
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func scanTransaction(rows *sql.Rows) (model.Transaction, error) {
	var t model.Transaction
	var typ, createdRaw string
	if err := rows.Scan(
		&t.ID, &t.UserID, &t.CategoryID, &t.CategoryName, &t.CategoryColor,
		&typ, &t.AmountPaise, &t.OccurredOn, &t.Note, &createdRaw,
	); err != nil {
		return model.Transaction{}, fmt.Errorf("scan transaction: %w", err)
	}
	t.Type = model.CategoryType(typ)
	parsed, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("parse transaction created_at: %w", err)
	}
	t.CreatedAt = parsed
	return t, nil
}
