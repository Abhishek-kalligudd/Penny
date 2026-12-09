package handler

import (
	"net/http"

	"penny/internal/middleware"
	"penny/internal/service"
)

type ExportHandler struct {
	svc *service.ExportService
}

func NewExportHandler(svc *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc}
}

func (h *ExportHandler) TransactionsCSV(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	filter, err := parseTransactionFilter(r, userID)
	if err != nil {
		HandleError(w, r, err)
		return
	}

	headersWritten := false
	err = h.svc.ExportTransactionsCSV(r.Context(), filter, w, func() {
		headersWritten = true
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="transactions.csv"`)
		w.WriteHeader(http.StatusOK)
	})
	if err != nil && !headersWritten {
		HandleError(w, r, err)
	}
}
