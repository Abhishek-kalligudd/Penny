package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"

	"penny/internal/auth"
	"penny/internal/config"
	"penny/internal/model"
	"penny/internal/repository"
)

const (
	demoEmail    = "demo@penny.in"
	demoPassword = "DemoPass123!"
	demoName     = "Aarav Sharma"
)

func main() {
	reset := flag.Bool("reset", false, "Delete existing demo user data and re-seed")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	db, err := repository.OpenSQLite(ctx, cfg.DatabasePath)
	if err != nil {
		slog.Error("failed to open sqlite", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := repository.RunMigrations(db); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	if err := SeedDemoUser(ctx, db, time.Now(), *reset); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func SeedDemoUser(ctx context.Context, db *sql.DB, now time.Time, reset bool) error {
	authRepo := repository.NewAuthRepository(db)
	existing, err := authRepo.GetUserByEmail(ctx, demoEmail)
	if err == nil {
		if !reset {
			fmt.Printf("Demo user %s already exists (pass -reset to recreate).\n", demoEmail)
			return nil
		}
		if err := deleteUserData(ctx, db, existing.ID); err != nil {
			return err
		}
	} else if !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("check existing demo user: %w", err)
	}

	hash, err := auth.HashPassword(demoPassword)
	if err != nil {
		return err
	}

	nowUTC := now.UTC()
	user := model.User{
		ID:           uuid.NewString(),
		Email:        demoEmail,
		Name:         demoName,
		PasswordHash: hash,
		CreatedAt:    nowUTC,
	}

	categories := make([]model.Category, 0, len(model.DefaultCategories))
	catByName := make(map[string]model.Category, len(model.DefaultCategories))
	for _, seed := range model.DefaultCategories {
		cat := model.Category{
			ID:        uuid.NewString(),
			UserID:    user.ID,
			Name:      seed.Name,
			Type:      seed.Type,
			Color:     seed.Color,
			CreatedAt: nowUTC,
		}
		categories = append(categories, cat)
		catByName[seed.Name] = cat
	}

	if err := authRepo.CreateUserWithDefaultCategories(ctx, user, categories); err != nil {
		return fmt.Errorf("create demo user: %w", err)
	}

	txns := generateDemoTransactions(user.ID, catByName, nowUTC)

	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() { _ = sqlTx.Rollback() }()

	stmt, err := sqlTx.PrepareContext(ctx,
		`INSERT INTO transactions (id, user_id, category_id, type, amount_paise, occurred_on, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return fmt.Errorf("prepare transaction insert: %w", err)
	}
	defer stmt.Close()

	for _, t := range txns {
		if _, err := stmt.ExecContext(ctx,
			t.ID, t.UserID, t.CategoryID, string(t.Type), t.AmountPaise, t.OccurredOn, t.Note, t.CreatedAt.Format(time.RFC3339Nano),
		); err != nil {
			return fmt.Errorf("insert seeded transaction: %w", err)
		}
	}

	currentMonth := nowUTC.Format("2006-01")
	spentThisMonth := make(map[string]int64)
	for _, t := range txns {
		if t.Type == model.CategoryTypeExpense && len(t.OccurredOn) >= 7 && t.OccurredOn[:7] == currentMonth {
			spentThisMonth[t.CategoryID] += t.AmountPaise
		}
	}

	budgetConfigs := []struct {
		category string
		limit    int64
	}{
		// Pick limits relative to current-month spending so ok, warning, and over states all appear.
		{category: "Food", limit: maxInt64(800000, (spentThisMonth[catByName["Food"].ID]*100)/90)},
		{category: "Transport", limit: maxInt64(450000, spentThisMonth[catByName["Transport"].ID]*2)},
		{category: "Rent", limit: 2200000},
		{category: "Bills", limit: maxInt64(500000, (spentThisMonth[catByName["Bills"].ID]*100)/88)},
		{category: "Shopping", limit: maxInt64(300000, spentThisMonth[catByName["Shopping"].ID]-50000)},
		{category: "Health", limit: maxInt64(250000, spentThisMonth[catByName["Health"].ID]*2)},
		{category: "Entertainment", limit: maxInt64(300000, spentThisMonth[catByName["Entertainment"].ID]*2)},
	}

	bStmt, err := sqlTx.PrepareContext(ctx,
		`INSERT INTO budgets (id, user_id, category_id, month, limit_paise, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return fmt.Errorf("prepare budget insert: %w", err)
	}
	defer bStmt.Close()

	for _, b := range budgetConfigs {
		cat := catByName[b.category]
		if _, err := bStmt.ExecContext(ctx,
			uuid.NewString(), user.ID, cat.ID, currentMonth, b.limit, nowUTC.Format(time.RFC3339Nano),
		); err != nil {
			return fmt.Errorf("insert seeded budget: %w", err)
		}
	}

	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}

	fmt.Printf("Seeded demo user %s (password: %s) with %d transactions and %d budgets.\n",
		demoEmail, demoPassword, len(txns), len(budgetConfigs))
	return nil
}

func deleteUserData(ctx context.Context, db *sql.DB, userID string) error {
	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = sqlTx.Rollback() }()

	for _, q := range []string{
		`DELETE FROM budgets WHERE user_id = ?`,
		`DELETE FROM transactions WHERE user_id = ?`,
		`DELETE FROM categories WHERE user_id = ?`,
		`DELETE FROM refresh_tokens WHERE user_id = ?`,
		`DELETE FROM users WHERE id = ?`,
	} {
		if _, err := sqlTx.ExecContext(ctx, q, userID); err != nil {
			return fmt.Errorf("cleanup user data: %w", err)
		}
	}
	return sqlTx.Commit()
}

func generateDemoTransactions(userID string, cats map[string]model.Category, now time.Time) []model.Transaction {
	rng := rand.New(rand.NewSource(42))
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	type template struct {
		cat   string
		notes []string
		minP  int64
		maxP  int64
	}

	frequentTemplates := []template{
		{cat: "Food", notes: []string{"Swiggy dinner order", "Zomato lunch bowl", "Zepto fresh groceries", "BigBasket weekly groceries", "Darshini breakfast & filter coffee", "Local vegetable market", "Third Wave Coffee", "Swiggy Instamart"}, minP: 12000, maxP: 145000},
		{cat: "Transport", notes: []string{"Uber Auto to office", "Ola Cab ride", "Metro smart card recharge", "Uber airport/station trip", "Petrol pump refill", "Rapido bike ride"}, minP: 8500, maxP: 65000},
		{cat: "Shopping", notes: []string{"Amazon household order", "Flipkart electronics accessory", "Myntra apparel", "Decathlon fitness gear", "DMart monthly essentials"}, minP: 39900, maxP: 349900},
		{cat: "Health", notes: []string{"Apollo Pharmacy", "1mg medicines", "Cult.fit monthly pass", "Dental checkup"}, minP: 25000, maxP: 199900},
		{cat: "Entertainment", notes: []string{"BookMyShow movie tickets", "Spotify Premium", "Weekend cafe & board games", "Kindle eBook"}, minP: 11900, maxP: 120000},
		{cat: "Other", notes: []string{"Urban Company home cleaning", "Dry cleaning & laundry", "Gift for friend", "Courier charges"}, minP: 15000, maxP: 160000},
	}

	var txns []model.Transaction
	addTx := func(catName string, amountPaise int64, d time.Time, note string) {
		cat := cats[catName]
		txns = append(txns, model.Transaction{
			ID:          uuid.NewString(),
			UserID:      userID,
			CategoryID:  cat.ID,
			Type:        cat.Type,
			AmountPaise: amountPaise,
			OccurredOn:  d.Format("2006-01-02"),
			Note:        note,
			CreatedAt:   d.Add(12 * time.Hour),
		})
	}

	firstOfCurrentMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)

	// Monthly fixed income and bills over the last 6 months.
	for mOffset := 5; mOffset >= 0; mOffset-- {
		monthStart := firstOfCurrentMonth.AddDate(0, -mOffset, 0)
		monthEnd := monthStart.AddDate(0, 1, -1)
		if monthEnd.After(today) {
			monthEnd = today
		}

		// Salary on the 1st.
		addTx("Salary", 8500000, monthStart, "Monthly salary credit")

		// Rent on the 2nd (or 1st if current month is on the 1st).
		rentDay := monthStart.AddDate(0, 0, 1)
		if rentDay.After(monthEnd) {
			rentDay = monthStart
		}
		addTx("Rent", 2200000, rentDay, "Apartment monthly rent")

		// Bills scattered in early/mid month up to monthEnd.
		billItems := []struct {
			dayOffset int
			amount    int64
			note      string
		}{
			{4, 245000 + int64(rng.Intn(8))*10000, "BESCOM electricity bill"},
			{6, 99900, "Airtel Fiber broadband"},
			{9, 64900, "Netflix subscription"},
			{14, 59900, "Jio mobile postpaid"},
		}
		for _, bi := range billItems {
			d := monthStart.AddDate(0, 0, bi.dayOffset)
			if !d.After(monthEnd) {
				addTx("Bills", bi.amount, d, bi.note)
			}
		}

		// Occasional freelance income in alternate months.
		if mOffset%2 == 1 {
			fd := monthStart.AddDate(0, 0, 17)
			if !fd.After(monthEnd) {
				addTx("Freelance", 1800000+int64(rng.Intn(4))*350000, fd, "Freelance backend consulting")
			}
		}
	}

	// Fill remaining transactions across the last ~180 days up to ~300 total.
	startDate := firstOfCurrentMonth.AddDate(0, -5, 0)
	totalDays := int(today.Sub(startDate).Hours()/24) + 1
	if totalDays < 1 {
		totalDays = 1
	}

	for len(txns) < 300 {
		// Weight Food and Transport higher so spending patterns look realistic.
		pick := rng.Intn(100)
		var tmpl template
		switch {
		case pick < 42:
			tmpl = frequentTemplates[0] // Food
		case pick < 68:
			tmpl = frequentTemplates[1] // Transport
		case pick < 78:
			tmpl = frequentTemplates[2] // Shopping
		case pick < 85:
			tmpl = frequentTemplates[3] // Health
		case pick < 93:
			tmpl = frequentTemplates[4] // Entertainment
		default:
			tmpl = frequentTemplates[5] // Other
		}

		dayOffset := rng.Intn(totalDays)
		d := startDate.AddDate(0, 0, dayOffset)
		note := tmpl.notes[rng.Intn(len(tmpl.notes))]
		span := tmpl.maxP - tmpl.minP
		amt := tmpl.minP + (rng.Int63n(span/100+1) * 100)
		addTx(tmpl.cat, amt, d, note)
	}

	return txns
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
