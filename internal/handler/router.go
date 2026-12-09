package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"

	"penny/internal/apperror"
	"penny/internal/auth"
	"penny/internal/middleware"
)

type RouterConfig struct {
	Logger              *slog.Logger
	TokenManager        *auth.TokenManager
	CORSAllowedOrigins  []string
	AuthRateLimitPerMin int
	Health              *HealthHandler
	Auth                *AuthHandler
	Categories          *CategoryHandler
	Transactions        *TransactionHandler
	Budgets             *BudgetHandler
	Reports             *ReportHandler
	Export              *ExportHandler
}

func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(middleware.Recoverer(cfg.Logger))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.MaxBodySize(1 << 20)) // 1 MiB
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Content-Disposition"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(middleware.Logger(cfg.Logger))

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		HandleError(w, req, apperror.NotFound("NOT_FOUND", "Endpoint not found"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		HandleError(w, req, &apperror.AppError{
			Status:  http.StatusMethodNotAllowed,
			Code:    "METHOD_NOT_ALLOWED",
			Message: "Method not allowed",
		})
	})

	r.Get("/health/live", cfg.Health.Live)
	r.Get("/health/ready", cfg.Health.Ready)

	rateLimit := cfg.AuthRateLimitPerMin
	if rateLimit <= 0 {
		rateLimit = 20
	}
	authLimiter := httprate.Limit(
		rateLimit,
		time.Minute,
		httprate.WithKeyFuncs(httprate.KeyByIP),
		httprate.WithLimitHandler(func(w http.ResponseWriter, req *http.Request) {
			HandleError(w, req, apperror.TooManyRequests("RATE_LIMITED", "Too many authentication attempts. Please try again shortly."))
		}),
	)

	r.Route("/api", func(api chi.Router) {
		api.Route("/auth", func(ar chi.Router) {
			ar.With(authLimiter).Post("/register", cfg.Auth.Register)
			ar.With(authLimiter).Post("/login", cfg.Auth.Login)
			ar.Post("/refresh", cfg.Auth.Refresh)
			ar.Post("/logout", cfg.Auth.Logout)
		})

		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Authenticate(cfg.TokenManager))

			if cfg.Categories != nil {
				protected.Route("/categories", func(cr chi.Router) {
					cr.Get("/", cfg.Categories.List)
					cr.Post("/", cfg.Categories.Create)
					cr.Patch("/{id}", cfg.Categories.Rename)
					cr.Put("/{id}", cfg.Categories.Rename)
					cr.Delete("/{id}", cfg.Categories.Delete)
				})
			}

			if cfg.Transactions != nil {
				protected.Route("/transactions", func(tr chi.Router) {
					tr.Get("/", cfg.Transactions.List)
					tr.Post("/", cfg.Transactions.Create)
					tr.Put("/{id}", cfg.Transactions.Update)
					tr.Patch("/{id}", cfg.Transactions.Update)
					tr.Delete("/{id}", cfg.Transactions.Delete)
				})
			}

			if cfg.Budgets != nil {
				protected.Route("/budgets", func(br chi.Router) {
					br.Get("/", cfg.Budgets.List)
					br.Put("/", cfg.Budgets.Upsert)
					br.Post("/", cfg.Budgets.Upsert)
					br.Delete("/{id}", cfg.Budgets.Delete)
				})
			}

			if cfg.Reports != nil {
				protected.Route("/reports", func(rr chi.Router) {
					rr.Get("/summary", cfg.Reports.Summary)
					rr.Get("/spending-by-category", cfg.Reports.SpendingByCategory)
					rr.Get("/monthly-trend", cfg.Reports.MonthlyTrend)
					rr.Get("/daily-spending", cfg.Reports.DailySpending)
					rr.Get("/top-expenses", cfg.Reports.TopExpenses)
				})
			}

			if cfg.Export != nil {
				protected.Get("/export/transactions.csv", cfg.Export.TransactionsCSV)
			}
		})
	})

	return r
}
