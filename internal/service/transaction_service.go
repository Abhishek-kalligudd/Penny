package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"penny/internal/apperror"
	"penny/internal/model"
	"penny/internal/repository"
)

type TransactionInput struct {
	CategoryID  string
	Type        model.CategoryType
	AmountPaise int64
	OccurredOn  string
	Note        string
}

type TransactionService struct {
	txRepo  *repository.TransactionRepository
	catRepo *repository.CategoryRepository
	now     func() time.Time
}

func NewTransactionService(txRepo *repository.TransactionRepository, catRepo *repository.CategoryRepository) *TransactionService {
	return &TransactionService{
		txRepo:  txRepo,
		catRepo: catRepo,
		now:     time.Now,
	}
}

func (s *TransactionService) WithClock(now func() time.Time) *TransactionService {
	s.now = now
	return s
}

func (s *TransactionService) Create(ctx context.Context, userID string, in TransactionInput) (model.Transaction, error) {
	if err := s.validateInput(in); err != nil {
		return model.Transaction{}, err
	}

	cat, err := s.catRepo.GetByID(ctx, userID, in.CategoryID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Transaction{}, apperror.NotFound("CATEGORY_NOT_FOUND", "Category not found")
		}
		return model.Transaction{}, apperror.Internal(err)
	}
	if cat.Type != in.Type {
		return model.Transaction{}, apperror.BadRequest("CATEGORY_TYPE_MISMATCH", "Transaction type must match the category type",
			apperror.FieldError{Field: "type", Message: "does not match category type " + string(cat.Type)})
	}

	item := model.Transaction{
		ID:          uuid.NewString(),
		UserID:      userID,
		CategoryID:  in.CategoryID,
		Type:        in.Type,
		AmountPaise: in.AmountPaise,
		OccurredOn:  in.OccurredOn,
		Note:        strings.TrimSpace(in.Note),
		CreatedAt:   s.now().UTC(),
	}

	created, err := s.txRepo.Create(ctx, item)
	if err != nil {
		return model.Transaction{}, apperror.Internal(err)
	}
	return created, nil
}

func (s *TransactionService) Update(ctx context.Context, userID, id string, in TransactionInput) (model.Transaction, error) {
	if err := s.validateInput(in); err != nil {
		return model.Transaction{}, err
	}

	if _, err := s.txRepo.GetByID(ctx, userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Transaction{}, apperror.NotFound("TRANSACTION_NOT_FOUND", "Transaction not found")
		}
		return model.Transaction{}, apperror.Internal(err)
	}

	cat, err := s.catRepo.GetByID(ctx, userID, in.CategoryID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Transaction{}, apperror.NotFound("CATEGORY_NOT_FOUND", "Category not found")
		}
		return model.Transaction{}, apperror.Internal(err)
	}
	if cat.Type != in.Type {
		return model.Transaction{}, apperror.BadRequest("CATEGORY_TYPE_MISMATCH", "Transaction type must match the category type",
			apperror.FieldError{Field: "type", Message: "does not match category type " + string(cat.Type)})
	}

	item := model.Transaction{
		ID:          id,
		UserID:      userID,
		CategoryID:  in.CategoryID,
		Type:        in.Type,
		AmountPaise: in.AmountPaise,
		OccurredOn:  in.OccurredOn,
		Note:        strings.TrimSpace(in.Note),
	}

	updated, err := s.txRepo.Update(ctx, item)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Transaction{}, apperror.NotFound("TRANSACTION_NOT_FOUND", "Transaction not found")
		}
		return model.Transaction{}, apperror.Internal(err)
	}
	return updated, nil
}

func (s *TransactionService) Delete(ctx context.Context, userID, id string) error {
	if err := s.txRepo.Delete(ctx, userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("TRANSACTION_NOT_FOUND", "Transaction not found")
		}
		return apperror.Internal(err)
	}
	return nil
}

func (s *TransactionService) List(ctx context.Context, filter model.TransactionFilter) (model.PagedResponse[model.Transaction], error) {
	normalized, err := NormalizeTransactionFilter(filter)
	if err != nil {
		return model.PagedResponse[model.Transaction]{}, err
	}

	items, total, err := s.txRepo.List(ctx, normalized)
	if err != nil {
		return model.PagedResponse[model.Transaction]{}, apperror.Internal(err)
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + normalized.Size - 1) / normalized.Size
	}

	return model.PagedResponse[model.Transaction]{
		Items:      items,
		Page:       normalized.Page,
		Size:       normalized.Size,
		TotalItems: total,
		TotalPages: totalPages,
	}, nil
}

func NormalizeTransactionFilter(filter model.TransactionFilter) (model.TransactionFilter, error) {
	if filter.Type != "" && filter.Type != string(model.CategoryTypeIncome) && filter.Type != string(model.CategoryTypeExpense) {
		return filter, apperror.BadRequest("INVALID_FILTER", "Type must be income or expense",
			apperror.FieldError{Field: "type", Message: "must be income or expense"})
	}
	if filter.From != "" {
		if _, err := ParseDate(filter.From); err != nil {
			return filter, apperror.BadRequest("INVALID_FILTER", "Invalid from date",
				apperror.FieldError{Field: "from", Message: err.Error()})
		}
	}
	if filter.To != "" {
		if _, err := ParseDate(filter.To); err != nil {
			return filter, apperror.BadRequest("INVALID_FILTER", "Invalid to date",
				apperror.FieldError{Field: "to", Message: err.Error()})
		}
	}
	if filter.From != "" && filter.To != "" && filter.From > filter.To {
		return filter, apperror.BadRequest("INVALID_FILTER", "from date cannot be after to date",
			apperror.FieldError{Field: "from", Message: "cannot be after to"})
	}

	if filter.SortBy == "" {
		filter.SortBy = "date"
	}
	if filter.SortBy != "date" && filter.SortBy != "amount" {
		return filter, apperror.BadRequest("INVALID_SORT", "Sort field must be date or amount",
			apperror.FieldError{Field: "sortBy", Message: "must be date or amount"})
	}

	if filter.SortDir == "" {
		filter.SortDir = "desc"
	}
	filter.SortDir = strings.ToLower(filter.SortDir)
	if filter.SortDir != "asc" && filter.SortDir != "desc" {
		return filter, apperror.BadRequest("INVALID_SORT", "Sort direction must be asc or desc",
			apperror.FieldError{Field: "sortDir", Message: "must be asc or desc"})
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Size <= 0 {
		filter.Size = 20
	}
	if filter.Size > 100 {
		filter.Size = 100
	}
	filter.Search = strings.TrimSpace(filter.Search)
	return filter, nil
}

func (s *TransactionService) validateInput(in TransactionInput) error {
	if in.AmountPaise <= 0 {
		return apperror.BadRequest("VALIDATION_ERROR", "Validation failed",
			apperror.FieldError{Field: "amountPaise", Message: "must be greater than 0"})
	}
	if err := ValidateOccurredOn(in.OccurredOn, s.now().UTC()); err != nil {
		return apperror.BadRequest("VALIDATION_ERROR", "Validation failed",
			apperror.FieldError{Field: "occurredOn", Message: err.Error()})
	}
	return nil
}
