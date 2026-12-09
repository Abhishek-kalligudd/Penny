package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"penny/internal/middleware"
	"penny/internal/service"
)

type BudgetHandler struct {
	svc      *service.BudgetService
	validate *validator.Validate
}

func NewBudgetHandler(svc *service.BudgetService, validate *validator.Validate) *BudgetHandler {
	return &BudgetHandler{svc: svc, validate: validate}
}

type upsertBudgetRequest struct {
	CategoryID string `json:"categoryId" validate:"required"`
	Month      string `json:"month" validate:"required"`
	LimitPaise *int64 `json:"limitPaise" validate:"required,gte=0"`
}

func (h *BudgetHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	month := r.URL.Query().Get("month")

	items, err := h.svc.ListByMonth(r.Context(), userID, month)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *BudgetHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	var req upsertBudgetRequest
	if err := DecodeAndValidate(w, r, h.validate, &req); err != nil {
		HandleError(w, r, err)
		return
	}

	budget, err := h.svc.Upsert(r.Context(), userID, req.CategoryID, req.Month, *req.LimitPaise)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, budget)
}

func (h *BudgetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(r.Context(), userID, id); err != nil {
		HandleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
