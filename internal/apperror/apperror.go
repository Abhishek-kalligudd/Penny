package apperror

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Status      int          `json:"status"`
	Code        string       `json:"code"`
	Message     string       `json:"message"`
	FieldErrors []FieldError `json:"fieldErrors"`
	RequestID   string       `json:"requestId"`
}

type AppError struct {
	Status      int
	Code        string
	Message     string
	FieldErrors []FieldError
	Err         error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func BadRequest(code, msg string, fieldErrors ...FieldError) *AppError {
	return &AppError{
		Status:      http.StatusBadRequest,
		Code:        code,
		Message:     msg,
		FieldErrors: fieldErrors,
	}
}

func Unauthorized(code, msg string) *AppError {
	return &AppError{
		Status:  http.StatusUnauthorized,
		Code:    code,
		Message: msg,
	}
}

func Forbidden(code, msg string) *AppError {
	return &AppError{
		Status:  http.StatusForbidden,
		Code:    code,
		Message: msg,
	}
}

func NotFound(code, msg string) *AppError {
	return &AppError{
		Status:  http.StatusNotFound,
		Code:    code,
		Message: msg,
	}
}

func Conflict(code, msg string) *AppError {
	return &AppError{
		Status:  http.StatusConflict,
		Code:    code,
		Message: msg,
	}
}

func TooManyRequests(code, msg string) *AppError {
	return &AppError{
		Status:  http.StatusTooManyRequests,
		Code:    code,
		Message: msg,
	}
}

func Internal(err error) *AppError {
	return &AppError{
		Status:  http.StatusInternalServerError,
		Code:    "INTERNAL_ERROR",
		Message: "An unexpected error occurred",
		Err:     err,
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, requestID string, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = Internal(err)
	}

	if appErr.Status >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "internal server error",
			"requestId", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
	}

	fieldErrors := appErr.FieldErrors
	if fieldErrors == nil {
		fieldErrors = []FieldError{}
	}

	resp := ErrorResponse{
		Status:      appErr.Status,
		Code:        appErr.Code,
		Message:     appErr.Message,
		FieldErrors: fieldErrors,
		RequestID:   requestID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.Status)
	_ = json.NewEncoder(w).Encode(resp)
}
