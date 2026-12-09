package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"penny/internal/apperror"
	"penny/internal/middleware"
	"penny/internal/model"
	"penny/internal/service"
)

type TransactionHandler struct {
	svc      *service.TransactionService
	validate *validator.Validate
}

func NewTransactionHandler(svc *service.TransactionService, validate *validator.Validate) *TransactionHandler {
	return &TransactionHandler{svc: svc, validate: validate}
}

type transactionRequest struct {
	CategoryID  string             `json:"categoryId" validate:"required"`
	Type        model.CategoryType `json:"type" validate:"required,oneof=income expense"`
	AmountPaise int64              `json:"amountPaise" validate:"required,gt=0"`
	OccurredOn  string             `json:"occurredOn" validate:"required"`
	Note        string             `json:"note" validate:"max=500"`
}

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	filter, err := parseTransactionFilter(r, userID)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	res, err := h.svc.List(r.Context(), filter)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	var req transactionRequest
	if err := DecodeAndValidate(w, r, h.validate, &req); err != nil {
		HandleError(w, r, err)
		return
	}

	created, err := h.svc.Create(r.Context(), userID, service.TransactionInput{
		CategoryID:  req.CategoryID,
		Type:        req.Type,
		AmountPaise: req.AmountPaise,
		OccurredOn:  req.OccurredOn,
		Note:        req.Note,
	})
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *TransactionHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")
	var req transactionRequest
	if err := DecodeAndValidate(w, r, h.validate, &req); err != nil {
		HandleError(w, r, err)
		return
	}

	updated, err := h.svc.Update(r.Context(), userID, id, service.TransactionInput{
		CategoryID:  req.CategoryID,
		Type:        req.Type,
		AmountPaise: req.AmountPaise,
		OccurredOn:  req.OccurredOn,
		Note:        req.Note,
	})
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *TransactionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")

	if err := h.svc.Delete(r.Context(), userID, id); err != nil {
		HandleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseTransactionFilter(r *http.Request, userID string) (model.TransactionFilter, error) {
	q := r.URL.Query()
	search := q.Get("q")
	if search == "" {
		search = q.Get("search")
	}

	page := 1
	if raw := q.Get("page"); raw != "" {
		p, err := strconv.Atoi(raw)
		if err != nil || p < 1 {
			return model.TransactionFilter{}, apperror.BadRequest("INVALID_FILTER", "Invalid page parameter",
				apperror.FieldError{Field: "page", Message: "must be a positive integer"})
		}
		page = p
	}

	size := 20
	if raw := q.Get("size"); raw != "" {
		s, err := strconv.Atoi(raw)
		if err != nil || s < 1 || s > 100 {
			return model.TransactionFilter{}, apperror.BadRequest("INVALID_FILTER", "Invalid size parameter",
				apperror.FieldError{Field: "size", Message: "must be between 1 and 100"})
		}
		size = s
	}

	return model.TransactionFilter{
		UserID:     userID,
		Type:       q.Get("type"),
		CategoryID: q.Get("categoryId"),
		From:       q.Get("from"),
		To:         q.Get("to"),
		Search:     search,
		SortBy:     q.Get("sortBy"),
		SortDir:    q.Get("sortDir"),
		Page:       page,
		Size:       size,
	}, nil
}
