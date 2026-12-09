package handler

import (
	"net/http"
	"strconv"

	"penny/internal/apperror"
	"penny/internal/middleware"
	"penny/internal/service"
)

type ReportHandler struct {
	svc *service.ReportService
}

func NewReportHandler(svc *service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) Summary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	q := r.URL.Query()
	res, err := h.svc.Summary(r.Context(), userID, q.Get("month"), q.Get("from"), q.Get("to"))
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}

func (h *ReportHandler) SpendingByCategory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	q := r.URL.Query()
	res, err := h.svc.SpendingByCategory(r.Context(), userID, q.Get("month"), q.Get("from"), q.Get("to"))
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}

func (h *ReportHandler) MonthlyTrend(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	q := r.URL.Query()
	months := 6
	if raw := q.Get("months"); raw != "" {
		m, err := strconv.Atoi(raw)
		if err != nil {
			HandleError(w, r, apperror.BadRequest("INVALID_FILTER", "months must be 6 or 12",
				apperror.FieldError{Field: "months", Message: "must be 6 or 12"}))
			return
		}
		months = m
	}

	items, err := h.svc.MonthlyTrend(r.Context(), userID, q.Get("month"), months)
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *ReportHandler) DailySpending(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	q := r.URL.Query()
	items, err := h.svc.DailySpending(r.Context(), userID, q.Get("month"), q.Get("from"), q.Get("to"))
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *ReportHandler) TopExpenses(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	q := r.URL.Query()
	items, err := h.svc.TopExpenses(r.Context(), userID, q.Get("month"), q.Get("from"), q.Get("to"))
	if err != nil {
		HandleError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}
