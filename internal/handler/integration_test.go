package handler_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"penny/internal/auth"
	"penny/internal/handler"
	"penny/internal/model"
	"penny/internal/repository"
	"penny/internal/service"
)

type testApp struct {
	router http.Handler
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "penny-test.db")
	db, err := repository.OpenSQLite(ctx, dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, repository.RunMigrations(db))

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	tokenMgr := auth.NewTokenManager("integration-test-secret-32-bytes-ok", 15*time.Minute)

	authRepo := repository.NewAuthRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	budgetRepo := repository.NewBudgetRepository(db)
	reportRepo := repository.NewReportRepository(db)

	authSvc := service.NewAuthService(authRepo, tokenMgr, 7*24*time.Hour)
	catSvc := service.NewCategoryService(catRepo)
	txSvc := service.NewTransactionService(txRepo, catRepo)
	budgetSvc := service.NewBudgetService(budgetRepo, catRepo)
	reportSvc := service.NewReportService(reportRepo)
	exportSvc := service.NewExportService(txRepo)

	validate := handler.NewValidator()
	router := handler.NewRouter(handler.RouterConfig{
		Logger:              logger,
		TokenManager:        tokenMgr,
		CORSAllowedOrigins:  []string{"http://localhost:5173"},
		AuthRateLimitPerMin: 100,
		Health:              handler.NewHealthHandler(db),
		Auth:                handler.NewAuthHandler(authSvc, validate),
		Categories:          handler.NewCategoryHandler(catSvc, validate),
		Transactions:        handler.NewTransactionHandler(txSvc, validate),
		Budgets:             handler.NewBudgetHandler(budgetSvc, validate),
		Reports:             handler.NewReportHandler(reportSvc),
		Export:              handler.NewExportHandler(exportSvc),
	})

	return &testApp{router: router}
}

func (a *testApp) doJSON(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func registerUser(t *testing.T, app *testApp, name, email, password string) service.AuthResult {
	t.Helper()
	rec := app.doJSON(t, http.MethodPost, "/api/auth/register", "", map[string]string{
		"name":     name,
		"email":    email,
		"password": password,
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var res service.AuthResult
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	return res
}

func TestIntegrationAuthAndHealth(t *testing.T) {
	app := newTestApp(t)

	// Health checks
	rec := app.doJSON(t, http.MethodGet, "/health/live", "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	rec = app.doJSON(t, http.MethodGet, "/health/ready", "", nil)
	require.Equal(t, http.StatusOK, rec.Code)

	// Register creates default categories
	reg := registerUser(t, app, "Alice", "alice@example.com", "Password123!")
	require.NotEmpty(t, reg.AccessToken)
	require.NotEmpty(t, reg.RefreshToken)

	catRec := app.doJSON(t, http.MethodGet, "/api/categories", reg.AccessToken, nil)
	require.Equal(t, http.StatusOK, catRec.Code)
	var catResp struct {
		Items []model.Category `json:"items"`
	}
	require.NoError(t, json.Unmarshal(catRec.Body.Bytes(), &catResp))
	require.Len(t, catResp.Items, len(model.DefaultCategories))

	// Login
	loginRec := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "alice@example.com",
		"password": "Password123!",
	})
	require.Equal(t, http.StatusOK, loginRec.Code)
	var loginRes service.AuthResult
	require.NoError(t, json.Unmarshal(loginRec.Body.Bytes(), &loginRes))

	// Refresh rotates token
	refreshRec := app.doJSON(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
		"refreshToken": loginRes.RefreshToken,
	})
	require.Equal(t, http.StatusOK, refreshRec.Code)
	var refreshRes service.AuthResult
	require.NoError(t, json.Unmarshal(refreshRec.Body.Bytes(), &refreshRes))
	require.NotEqual(t, loginRes.RefreshToken, refreshRes.RefreshToken)

	// Reusing old refresh token returns 401 and revokes user's rotated token too
	reuseRec := app.doJSON(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
		"refreshToken": loginRes.RefreshToken,
	})
	require.Equal(t, http.StatusUnauthorized, reuseRec.Code)

	afterReuseRec := app.doJSON(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
		"refreshToken": refreshRes.RefreshToken,
	})
	require.Equal(t, http.StatusUnauthorized, afterReuseRec.Code)

	// Logout with register's refresh token
	logoutRec := app.doJSON(t, http.MethodPost, "/api/auth/logout", "", map[string]string{
		"refreshToken": reg.RefreshToken,
	})
	require.Equal(t, http.StatusNoContent, logoutRec.Code)

	postLogoutRefresh := app.doJSON(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
		"refreshToken": reg.RefreshToken,
	})
	require.Equal(t, http.StatusUnauthorized, postLogoutRefresh.Code)
}

func TestIntegrationTransactionsIsolationAndCategories(t *testing.T) {
	app := newTestApp(t)
	alice := registerUser(t, app, "Alice", "alice@example.com", "Password123!")
	bob := registerUser(t, app, "Bob", "bob@example.com", "Password123!")

	// Get Alice's categories
	catRec := app.doJSON(t, http.MethodGet, "/api/categories", alice.AccessToken, nil)
	var catResp struct {
		Items []model.Category `json:"items"`
	}
	require.NoError(t, json.Unmarshal(catRec.Body.Bytes(), &catResp))

	catByName := map[string]model.Category{}
	for _, c := range catResp.Items {
		catByName[c.Name] = c
	}

	// Create transactions for Alice
	tx1Rec := app.doJSON(t, http.MethodPost, "/api/transactions", alice.AccessToken, map[string]any{
		"categoryId":  catByName["Food"].ID,
		"type":        "expense",
		"amountPaise": 45000,
		"occurredOn":  "2026-11-10",
		"note":        "Swiggy dinner",
	})
	require.Equal(t, http.StatusCreated, tx1Rec.Code, tx1Rec.Body.String())
	var tx1 model.Transaction
	require.NoError(t, json.Unmarshal(tx1Rec.Body.Bytes(), &tx1))

	tx2Rec := app.doJSON(t, http.MethodPost, "/api/transactions", alice.AccessToken, map[string]any{
		"categoryId":  catByName["Salary"].ID,
		"type":        "income",
		"amountPaise": 8500000,
		"occurredOn":  "2026-11-01",
		"note":        "November salary",
	})
	require.Equal(t, http.StatusCreated, tx2Rec.Code)

	tx3Rec := app.doJSON(t, http.MethodPost, "/api/transactions", alice.AccessToken, map[string]any{
		"categoryId":  catByName["Transport"].ID,
		"type":        "expense",
		"amountPaise": 15000,
		"occurredOn":  "2026-11-15",
		"note":        "Uber ride",
	})
	require.Equal(t, http.StatusCreated, tx3Rec.Code)

	// Filter & sort & pagination
	listRec := app.doJSON(t, http.MethodGet, "/api/transactions?type=expense&sortBy=amount&sortDir=asc&page=1&size=1", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, listRec.Code)
	var paged model.PagedResponse[model.Transaction]
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &paged))
	require.Equal(t, 2, paged.TotalItems)
	require.Equal(t, 2, paged.TotalPages)
	require.Len(t, paged.Items, 1)
	require.Equal(t, int64(15000), paged.Items[0].AmountPaise)

	searchRec := app.doJSON(t, http.MethodGet, "/api/transactions?q=swiggy", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, searchRec.Code)
	var searchPaged model.PagedResponse[model.Transaction]
	require.NoError(t, json.Unmarshal(searchRec.Body.Bytes(), &searchPaged))
	require.Equal(t, 1, searchPaged.TotalItems)
	require.Equal(t, tx1.ID, searchPaged.Items[0].ID)

	// Bob cannot read, edit, or delete Alice's transaction -> 404
	bobList := app.doJSON(t, http.MethodGet, "/api/transactions", bob.AccessToken, nil)
	var bobPaged model.PagedResponse[model.Transaction]
	require.NoError(t, json.Unmarshal(bobList.Body.Bytes(), &bobPaged))
	require.Equal(t, 0, bobPaged.TotalItems)

	bobEdit := app.doJSON(t, http.MethodPut, "/api/transactions/"+tx1.ID, bob.AccessToken, map[string]any{
		"categoryId":  catByName["Food"].ID,
		"type":        "expense",
		"amountPaise": 100,
		"occurredOn":  "2026-11-10",
		"note":        "hijack",
	})
	require.Equal(t, http.StatusNotFound, bobEdit.Code)

	bobDel := app.doJSON(t, http.MethodDelete, "/api/transactions/"+tx1.ID, bob.AccessToken, nil)
	require.Equal(t, http.StatusNotFound, bobDel.Code)

	// Category with transactions cannot be deleted -> 409, but can be renamed
	delUsedCat := app.doJSON(t, http.MethodDelete, "/api/categories/"+catByName["Food"].ID, alice.AccessToken, nil)
	require.Equal(t, http.StatusConflict, delUsedCat.Code)

	renameCat := app.doJSON(t, http.MethodPatch, "/api/categories/"+catByName["Food"].ID, alice.AccessToken, map[string]string{
		"name": "Dining & Groceries",
	})
	require.Equal(t, http.StatusOK, renameCat.Code)
	var renamed model.Category
	require.NoError(t, json.Unmarshal(renameCat.Body.Bytes(), &renamed))
	require.Equal(t, "Dining & Groceries", renamed.Name)

	// Unused category can be deleted -> 204
	delUnused := app.doJSON(t, http.MethodDelete, "/api/categories/"+catByName["Health"].ID, alice.AccessToken, nil)
	require.Equal(t, http.StatusNoContent, delUnused.Code)
}

func TestIntegrationBudgetsReportsAndCSVExport(t *testing.T) {
	app := newTestApp(t)
	alice := registerUser(t, app, "Alice", "alice@example.com", "Password123!")

	catRec := app.doJSON(t, http.MethodGet, "/api/categories", alice.AccessToken, nil)
	var catResp struct {
		Items []model.Category `json:"items"`
	}
	require.NoError(t, json.Unmarshal(catRec.Body.Bytes(), &catResp))
	catByName := map[string]model.Category{}
	for _, c := range catResp.Items {
		catByName[c.Name] = c
	}

	// Add transactions in 2026-11 and one in 2026-10
	txs := []map[string]any{
		{"categoryId": catByName["Salary"].ID, "type": "income", "amountPaise": 10000000, "occurredOn": "2026-11-01", "note": "Salary"},
		{"categoryId": catByName["Food"].ID, "type": "expense", "amountPaise": 500000, "occurredOn": "2026-11-05", "note": "Groceries"},
		{"categoryId": catByName["Food"].ID, "type": "expense", "amountPaise": 350000, "occurredOn": "2026-11-12", "note": "=SUM(A1)"},
		{"categoryId": catByName["Transport"].ID, "type": "expense", "amountPaise": 150000, "occurredOn": "2026-11-12", "note": "Cab"},
		{"categoryId": catByName["Food"].ID, "type": "expense", "amountPaise": 900000, "occurredOn": "2026-10-15", "note": "October food"},
	}
	for _, payload := range txs {
		rec := app.doJSON(t, http.MethodPost, "/api/transactions", alice.AccessToken, payload)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	}

	// Set Food budget for 2026-11 to ₹10,000 (1000000 paise); spent in 2026-11 is 850000 -> 85% warning
	b1 := app.doJSON(t, http.MethodPut, "/api/budgets", alice.AccessToken, map[string]any{
		"categoryId": catByName["Food"].ID,
		"month":      "2026-11",
		"limitPaise": 1000000,
	})
	require.Equal(t, http.StatusOK, b1.Code, b1.Body.String())
	var foodBudget model.Budget
	require.NoError(t, json.Unmarshal(b1.Body.Bytes(), &foodBudget))
	require.Equal(t, int64(850000), foodBudget.SpentPaise)
	require.Equal(t, int64(150000), foodBudget.RemainingPaise)
	require.Equal(t, 85.0, foodBudget.PercentUsed)
	require.Equal(t, model.BudgetStatusWarning, foodBudget.Status)

	// Set Transport budget to ₹2,000 (200000 paise); spent is 150000 -> 75% ok
	b2 := app.doJSON(t, http.MethodPut, "/api/budgets", alice.AccessToken, map[string]any{
		"categoryId": catByName["Transport"].ID,
		"month":      "2026-11",
		"limitPaise": 200000,
	})
	require.Equal(t, http.StatusOK, b2.Code)

	// List budgets for 2026-11
	bList := app.doJSON(t, http.MethodGet, "/api/budgets?month=2026-11", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, bList.Code)
	var bListResp struct {
		Items []model.Budget `json:"items"`
	}
	require.NoError(t, json.Unmarshal(bList.Body.Bytes(), &bListResp))
	require.Len(t, bListResp.Items, 2)

	// Reports: summary for 2026-11
	sumRec := app.doJSON(t, http.MethodGet, "/api/reports/summary?month=2026-11", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, sumRec.Code)
	var sum model.SummaryReport
	require.NoError(t, json.Unmarshal(sumRec.Body.Bytes(), &sum))
	require.Equal(t, int64(10000000), sum.TotalIncomePaise)
	require.Equal(t, int64(1000000), sum.TotalExpensePaise)
	require.Equal(t, int64(9000000), sum.NetSavingsPaise)
	require.Equal(t, 90.0, sum.SavingsRate)

	// Reports: spending by category
	catSpendRec := app.doJSON(t, http.MethodGet, "/api/reports/spending-by-category?month=2026-11", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, catSpendRec.Code)
	var catSpend model.SpendingByCategoryReport
	require.NoError(t, json.Unmarshal(catSpendRec.Body.Bytes(), &catSpend))
	require.Equal(t, int64(1000000), catSpend.TotalExpensePaise)
	require.Len(t, catSpend.Items, 2)
	require.Equal(t, "Food", catSpend.Items[0].CategoryName)
	require.Equal(t, int64(850000), catSpend.Items[0].AmountPaise)

	// Reports: daily spending includes zero-spend days (30 days in Nov)
	dailyRec := app.doJSON(t, http.MethodGet, "/api/reports/daily-spending?month=2026-11", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, dailyRec.Code)
	var dailyResp struct {
		Items []model.DailySpendingItem `json:"items"`
	}
	require.NoError(t, json.Unmarshal(dailyRec.Body.Bytes(), &dailyResp))
	require.Len(t, dailyResp.Items, 30)
	require.Equal(t, int64(0), dailyResp.Items[0].AmountPaise)      // 2026-11-01
	require.Equal(t, int64(500000), dailyResp.Items[11].AmountPaise) // 2026-11-12 (350000 + 150000)

	// Reports: monthly trend
	trendRec := app.doJSON(t, http.MethodGet, "/api/reports/monthly-trend?month=2026-11&months=6", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, trendRec.Code)
	var trendResp struct {
		Items []model.MonthlyTrendItem `json:"items"`
	}
	require.NoError(t, json.Unmarshal(trendRec.Body.Bytes(), &trendResp))
	require.Len(t, trendResp.Items, 6)
	require.Equal(t, "2026-10", trendResp.Items[4].Month)
	require.Equal(t, int64(900000), trendResp.Items[4].ExpensePaise)
	require.Equal(t, "2026-11", trendResp.Items[5].Month)
	require.Equal(t, int64(10000000), trendResp.Items[5].IncomePaise)

	// Reports: top expenses
	topRec := app.doJSON(t, http.MethodGet, "/api/reports/top-expenses?month=2026-11", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, topRec.Code)
	var topResp struct {
		Items []model.Transaction `json:"items"`
	}
	require.NoError(t, json.Unmarshal(topRec.Body.Bytes(), &topResp))
	require.Len(t, topResp.Items, 3)
	require.Equal(t, int64(500000), topResp.Items[0].AmountPaise)

	// CSV Export with filter & formula-injection escaping
	csvRec := app.doJSON(t, http.MethodGet, "/api/export/transactions.csv?from=2026-11-01&to=2026-11-30&type=expense", alice.AccessToken, nil)
	require.Equal(t, http.StatusOK, csvRec.Code)
	require.Contains(t, csvRec.Header().Get("Content-Type"), "text/csv")
	require.Contains(t, csvRec.Header().Get("Content-Disposition"), "transactions.csv")

	records, err := csv.NewReader(strings.NewReader(csvRec.Body.String())).ReadAll()
	require.NoError(t, err)
	require.Equal(t, []string{"date", "type", "category", "amount", "note"}, records[0])
	require.Len(t, records, 4) // header + 3 Nov expenses

	foundEscaped := false
	for _, row := range records[1:] {
		if row[4] == "'=SUM(A1)" {
			foundEscaped = true
			require.Equal(t, "3500.00", row[3])
		}
	}
	require.True(t, foundEscaped, "expected formula-escaped note in CSV: %v", records)
}
