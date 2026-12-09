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

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) List(ctx context.Context, userID, catType string) ([]model.Category, error) {
	if catType != "" && catType != string(model.CategoryTypeIncome) && catType != string(model.CategoryTypeExpense) {
		return nil, apperror.BadRequest("INVALID_FILTER", "Category type must be income or expense",
			apperror.FieldError{Field: "type", Message: "must be income or expense"})
	}
	items, err := s.repo.ListByUser(ctx, userID, catType)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *CategoryService) Create(ctx context.Context, userID, name string, catType model.CategoryType, color string) (model.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Category{}, apperror.BadRequest("VALIDATION_ERROR", "Validation failed",
			apperror.FieldError{Field: "name", Message: "is required"})
	}

	color = strings.TrimSpace(color)
	if color == "" {
		if catType == model.CategoryTypeIncome {
			color = "#15803D"
		} else {
			color = "#3F3F46"
		}
	}

	cat := model.Category{
		ID:        uuid.NewString(),
		UserID:    userID,
		Name:      name,
		Type:      catType,
		Color:     color,
		CreatedAt: time.Now().UTC(),
	}

	created, err := s.repo.Create(ctx, cat)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			return model.Category{}, apperror.Conflict("CATEGORY_EXISTS", "A category with this name and type already exists")
		}
		return model.Category{}, apperror.Internal(err)
	}
	return created, nil
}

func (s *CategoryService) Rename(ctx context.Context, userID, id, name string) (model.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Category{}, apperror.BadRequest("VALIDATION_ERROR", "Validation failed",
			apperror.FieldError{Field: "name", Message: "is required"})
	}

	updated, err := s.repo.Rename(ctx, userID, id, name)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return model.Category{}, apperror.NotFound("CATEGORY_NOT_FOUND", "Category not found")
		}
		if errors.Is(err, repository.ErrAlreadyExists) {
			return model.Category{}, apperror.Conflict("CATEGORY_EXISTS", "A category with this name and type already exists")
		}
		return model.Category{}, apperror.Internal(err)
	}
	return updated, nil
}

func (s *CategoryService) Delete(ctx context.Context, userID, id string) error {
	err := s.repo.Delete(ctx, userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.NotFound("CATEGORY_NOT_FOUND", "Category not found")
		}
		if errors.Is(err, repository.ErrConflict) {
			return apperror.Conflict("CATEGORY_IN_USE", "Category has existing transactions and cannot be deleted; rename it instead")
		}
		return apperror.Internal(err)
	}
	return nil
}
