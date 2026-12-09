package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"penny/internal/middleware"
	"penny/internal/model"
	"penny/internal/service"
)

type CategoryHandler struct {
	svc      *service.CategoryService
	validate *validator.Validate
}

func NewCategoryHandler(svc *service.CategoryService, validate *validator.Validate) *CategoryHandler {
	return &CategoryHandler{svc: svc, validate: validate}
}

type createCategoryRequest struct {
	Name  string             `json:"name" validate:"required,min=1,max=50"`
	Type  model.CategoryType `json:"type" validate:"required,oneof=income expense"`
	Color string             `json:"color" validate:"omitempty,max=20"`
}

type renameCategoryRequest struct {
	Name string `json:"name" validate:"required,min=1,max=50"`
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	catType := r.URL.Query().Get("type")

	items, err := h.svc.List(r.Context(), userID, catType)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	var req createCategoryRequest
	if err := DecodeAndValidate(w, r, h.validate, &req); err != nil {
		HandleError(w, r, err)
		return
	}

	created, err := h.svc.Create(r.Context(), userID, req.Name, req.Type, req.Color)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *CategoryHandler) Rename(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")
	var req renameCategoryRequest
	if err := DecodeAndValidate(w, r, h.validate, &req); err != nil {
		HandleError(w, r, err)
		return
	}

	updated, err := h.svc.Rename(r.Context(), userID, id, req.Name)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(r.Context(), userID, id); err != nil {
		HandleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
