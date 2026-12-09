package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"penny/internal/apperror"
	"penny/internal/middleware"
)

func NewValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})
	return v
}

func DecodeAndValidate(w http.ResponseWriter, r *http.Request, v *validator.Validate, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return apperror.BadRequest("PAYLOAD_TOO_LARGE", "Request body is too large")
		}
		if errors.Is(err, io.EOF) {
			return apperror.BadRequest("INVALID_JSON", "Request body is required")
		}
		return apperror.BadRequest("INVALID_JSON", "Invalid JSON payload")
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperror.BadRequest("INVALID_JSON", "Request body must contain a single JSON object")
	}

	if err := v.Struct(dst); err != nil {
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			fields := make([]apperror.FieldError, 0, len(valErrs))
			for _, fe := range valErrs {
				fields = append(fields, apperror.FieldError{
					Field:   fe.Field(),
					Message: formatValidationError(fe),
				})
			}
			return apperror.BadRequest("VALIDATION_ERROR", "Validation failed", fields...)
		}
		return apperror.BadRequest("VALIDATION_ERROR", "Validation failed")
	}

	return nil
}

func formatValidationError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return "must be at least " + fe.Param() + " characters"
	case "max":
		return "must be at most " + fe.Param() + " characters"
	case "gt":
		return "must be greater than " + fe.Param()
	case "gte":
		return "must be greater than or equal to " + fe.Param()
	case "oneof":
		return "must be one of: " + fe.Param()
	default:
		return "is invalid"
	}
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	apperror.WriteError(w, r, middleware.RequestIDFromContext(r.Context()), err)
}
