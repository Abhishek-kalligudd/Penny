package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"

	"penny/internal/apperror"
	"penny/internal/model"
	"penny/internal/repository"
)

type BudgetService struct {
	budgetRepo *repository.BudgetRepository
	catRepo    *repository.CategoryRepository
	now        func() time.Time
}

func NewBudgetService(budgetRepo *repository.BudgetRepository, catRepo *repository.CategoryRepository) *BudgetService {
	return &BudgetService{
		budgetRepo: budgetRepo,
		catRepo:    catRepo,
		now:        time.Now,
	}
}

func (s *BudgetService) Upsert(ctx context.Context, userID, categoryID, month string, limitPaise int64) (model.Budget, error) {
	if limitPaise < 0 {
		return model.Budget{}, apperror.BadRequest("VALIDATION_ERROR", "Validation failed",
			apperror.FieldError{Field: "limitPaise", Message: "must be 0 or greater"})
	}
	fromDate, toDate, _, err := ParseMonth(month)
	if err != nil {
		return model.Budget{}, apperror.BadRequest("VALIDATION_ERROR", "Validation failed",
			apperror.FieldError{Field: "month", Message: err.Error()})
	}

	cat, err := s.catRepo.GetByID(ctx, userID, categoryID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Budget{}, apperror.NotFound("CATEGORY_NOT_FOUND", "Category not found")
		}
		return model.Budget{}, apperror.Internal(err)
	}
	if cat.Type != model.CategoryTypeExpense {
		return model.Budget{}, apperror.BadRequest("INVALID_CATEGORY_TYPE", "Budgets can only be set for expense categories",
			apperror.FieldError{Field: "categoryId", Message: "must be an expense category"})
	}

	id, err := s.budgetRepo.Upsert(ctx, uuid.NewString(), userID, categoryID, month, limitPaise, s.now().UTC())
	if err != nil {
		return model.Budget{}, apperror.Internal(err)
	}

	row, err := s.budgetRepo.GetByIDWithSpent(ctx, userID, id, fromDate, toDate)
	if err != nil {
		return model.Budget{}, apperror.Internal(err)
	}
	return toBudgetModel(row), nil
}

func (s *BudgetService) ListByMonth(ctx context.Context, userID, month string) ([]model.Budget, error) {
	if month == "" {
		month = s.now().UTC().Format(monthLayout)
	}
	fromDate, toDate, _, err := ParseMonth(month)
	if err != nil {
		return nil, apperror.BadRequest("INVALID_FILTER", "Invalid month parameter",
			apperror.FieldError{Field: "month", Message: err.Error()})
	}

	rows, err := s.budgetRepo.ListByMonth(ctx, userID, month, fromDate, toDate)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	items := make([]model.Budget, 0, len(rows))
	for _, row := range rows {
		items = append(items, toBudgetModel(row))
	}
	return items, nil
}

func (s *BudgetService) Delete(ctx context.Context, userID, id string) error {
	if err := s.budgetRepo.Delete(ctx, userID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("BUDGET_NOT_FOUND", "Budget not found")
		}
		return apperror.Internal(err)
	}
	return nil
}

func CalculateBudgetProgress(limitPaise, spentPaise int64) (remainingPaise int64, percentUsed float64, status model.BudgetStatus) {
	remainingPaise = limitPaise - spentPaise
	if limitPaise <= 0 {
		if spentPaise > 0 {
			return remainingPaise, 100, model.BudgetStatusOver
		}
		return remainingPaise, 0, model.BudgetStatusOK
	}

	percentUsed = math.Round((float64(spentPaise)/float64(limitPaise))*1000) / 10
	switch {
	case spentPaise >= limitPaise:
		status = model.BudgetStatusOver
	case spentPaise*100 >= limitPaise*80:
		status = model.BudgetStatusWarning
	default:
		status = model.BudgetStatusOK
	}
	return remainingPaise, percentUsed, status
}

func toBudgetModel(row repository.BudgetRow) model.Budget {
	remaining, pct, status := CalculateBudgetProgress(row.LimitPaise, row.SpentPaise)
	return model.Budget{
		ID:             row.ID,
		UserID:         row.UserID,
		CategoryID:     row.CategoryID,
		CategoryName:   row.CategoryName,
		CategoryColor:  row.CategoryColor,
		Month:          row.Month,
		LimitPaise:     row.LimitPaise,
		SpentPaise:     row.SpentPaise,
		RemainingPaise: remaining,
		PercentUsed:    pct,
		Status:         status,
		CreatedAt:      row.CreatedAt,
	}
}
