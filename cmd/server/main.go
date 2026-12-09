package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"penny/internal/auth"
	"penny/internal/config"
	"penny/internal/handler"
	"penny/internal/repository"
	"penny/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := repository.OpenSQLite(ctx, cfg.DatabasePath)
	if err != nil {
		logger.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("failed to close database", "error", err)
		}
	}()

	if err := repository.RunMigrations(db); err != nil {
		logger.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	tokenMgr := auth.NewTokenManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	authRepo := repository.NewAuthRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	budgetRepo := repository.NewBudgetRepository(db)
	reportRepo := repository.NewReportRepository(db)

	authSvc := service.NewAuthService(authRepo, tokenMgr, cfg.RefreshTokenTTL)
	catSvc := service.NewCategoryService(catRepo)
	txSvc := service.NewTransactionService(txRepo, catRepo)
	budgetSvc := service.NewBudgetService(budgetRepo, catRepo)
	reportSvc := service.NewReportService(reportRepo)
	exportSvc := service.NewExportService(txRepo)

	validate := handler.NewValidator()
	healthHandler := handler.NewHealthHandler(db)
	authHandler := handler.NewAuthHandler(authSvc, validate)
	catHandler := handler.NewCategoryHandler(catSvc, validate)
	txHandler := handler.NewTransactionHandler(txSvc, validate)
	budgetHandler := handler.NewBudgetHandler(budgetSvc, validate)
	reportHandler := handler.NewReportHandler(reportSvc)
	exportHandler := handler.NewExportHandler(exportSvc)

	router := handler.NewRouter(handler.RouterConfig{
		Logger:              logger,
		TokenManager:        tokenMgr,
		CORSAllowedOrigins:  cfg.CORSAllowedOrigins,
		AuthRateLimitPerMin: 20,
		Health:              healthHandler,
		Auth:                authHandler,
		Categories:          catHandler,
		Transactions:        txHandler,
		Budgets:             budgetHandler,
		Reports:             reportHandler,
		Export:              exportHandler,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting server", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown error", "error", err)
		}
	case err := <-errCh:
		if err != nil {
			logger.Error("server exited with error", "error", err)
			os.Exit(1)
		}
	}
}
