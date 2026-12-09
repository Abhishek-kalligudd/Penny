package model

import "time"

type CategoryType string

const (
	CategoryTypeIncome  CategoryType = "income"
	CategoryTypeExpense CategoryType = "expense"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type RefreshToken struct {
	ID        string     `json:"id"`
	UserID    string     `json:"userId"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

type Category struct {
	ID        string       `json:"id"`
	UserID    string       `json:"userId"`
	Name      string       `json:"name"`
	Type      CategoryType `json:"type"`
	Color     string       `json:"color"`
	CreatedAt time.Time    `json:"createdAt"`
}

type DefaultCategorySeed struct {
	Name  string
	Type  CategoryType
	Color string
}

var DefaultCategories = []DefaultCategorySeed{
	{Name: "Salary", Type: CategoryTypeIncome, Color: "#15803D"},
	{Name: "Freelance", Type: CategoryTypeIncome, Color: "#166534"},
	{Name: "Food", Type: CategoryTypeExpense, Color: "#18181B"},
	{Name: "Transport", Type: CategoryTypeExpense, Color: "#3F3F46"},
	{Name: "Rent", Type: CategoryTypeExpense, Color: "#27272A"},
	{Name: "Shopping", Type: CategoryTypeExpense, Color: "#52525B"},
	{Name: "Bills", Type: CategoryTypeExpense, Color: "#71717A"},
	{Name: "Health", Type: CategoryTypeExpense, Color: "#14532D"},
	{Name: "Entertainment", Type: CategoryTypeExpense, Color: "#A1A1AA"},
	{Name: "Other", Type: CategoryTypeExpense, Color: "#D4D4D8"},
}

type Transaction struct {
	ID            string       `json:"id"`
	UserID        string       `json:"userId"`
	CategoryID    string       `json:"categoryId"`
	CategoryName  string       `json:"categoryName"`
	CategoryColor string       `json:"categoryColor"`
	Type          CategoryType `json:"type"`
	AmountPaise   int64        `json:"amountPaise"`
	OccurredOn    string       `json:"occurredOn"`
	Note          string       `json:"note"`
	CreatedAt     time.Time    `json:"createdAt"`
}

type TransactionFilter struct {
	UserID     string
	Type       string
	CategoryID string
	From       string
	To         string
	Search     string
	SortBy     string
	SortDir    string
	Page       int
	Size       int
}

type PagedResponse[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	Size       int `json:"size"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

type BudgetStatus string

const (
	BudgetStatusOK      BudgetStatus = "ok"
	BudgetStatusWarning BudgetStatus = "warning"
	BudgetStatusOver    BudgetStatus = "over"
)

type Budget struct {
	ID             string       `json:"id"`
	UserID         string       `json:"userId"`
	CategoryID     string       `json:"categoryId"`
	CategoryName   string       `json:"categoryName"`
	CategoryColor  string       `json:"categoryColor"`
	Month          string       `json:"month"`
	LimitPaise     int64        `json:"limitPaise"`
	SpentPaise     int64        `json:"spentPaise"`
	RemainingPaise int64        `json:"remainingPaise"`
	PercentUsed    float64      `json:"percentUsed"`
	Status         BudgetStatus `json:"status"`
	CreatedAt      time.Time    `json:"createdAt"`
}

type SummaryReport struct {
	From              string  `json:"from"`
	To                string  `json:"to"`
	TotalIncomePaise  int64   `json:"totalIncomePaise"`
	TotalExpensePaise int64   `json:"totalExpensePaise"`
	NetSavingsPaise   int64   `json:"netSavingsPaise"`
	SavingsRate       float64 `json:"savingsRate"`
}

type CategorySpendingItem struct {
	CategoryID    string  `json:"categoryId"`
	CategoryName  string  `json:"categoryName"`
	CategoryColor string  `json:"categoryColor"`
	AmountPaise   int64   `json:"amountPaise"`
	Percent       float64 `json:"percent"`
}

type SpendingByCategoryReport struct {
	From              string                 `json:"from"`
	To                string                 `json:"to"`
	TotalExpensePaise int64                  `json:"totalExpensePaise"`
	Items             []CategorySpendingItem `json:"items"`
}

type MonthlyTrendItem struct {
	Month        string `json:"month"`
	IncomePaise  int64  `json:"incomePaise"`
	ExpensePaise int64  `json:"expensePaise"`
}

type DailySpendingItem struct {
	Date        string `json:"date"`
	AmountPaise int64  `json:"amountPaise"`
}

