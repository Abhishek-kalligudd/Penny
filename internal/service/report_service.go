package service

import (
	"context"
	"math"
	"time"

	"penny/internal/apperror"
	"penny/internal/model"
	"penny/internal/repository"
)

type ReportService struct {
	repo *repository.ReportRepository
	now  func() time.Time
}

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *ReportService) WithClock(now func() time.Time) *ReportService {
	s.now = now
	return s
}

func (s *ReportService) Summary(ctx context.Context, userID, month, from, to string) (model.SummaryReport, error) {
	fromDate, toDate, err := ResolveDateRange(month, from, to, s.now().UTC())
	if err != nil {
		return model.SummaryReport{}, apperror.BadRequest("INVALID_DATE_RANGE", err.Error())
	}

	income, expense, err := s.repo.Summary(ctx, userID, fromDate, toDate)
	if err != nil {
		return model.SummaryReport{}, apperror.Internal(err)
	}

	return model.SummaryReport{
		From:              fromDate,
		To:                toDate,
		TotalIncomePaise:  income,
		TotalExpensePaise: expense,
		NetSavingsPaise:   income - expense,
		SavingsRate:       ComputeSavingsRate(income, expense),
	}, nil
}

func (s *ReportService) SpendingByCategory(ctx context.Context, userID, month, from, to string) (model.SpendingByCategoryReport, error) {
	fromDate, toDate, err := ResolveDateRange(month, from, to, s.now().UTC())
	if err != nil {
		return model.SpendingByCategoryReport{}, apperror.BadRequest("INVALID_DATE_RANGE", err.Error())
	}

	items, err := s.repo.SpendingByCategory(ctx, userID, fromDate, toDate)
	if err != nil {
		return model.SpendingByCategoryReport{}, apperror.Internal(err)
	}

	_, totalExpense, err := s.repo.Summary(ctx, userID, fromDate, toDate)
	if err != nil {
		return model.SpendingByCategoryReport{}, apperror.Internal(err)
	}

	if totalExpense > 0 {
		for i := range items {
			items[i].Percent = math.Round((float64(items[i].AmountPaise)/float64(totalExpense))*1000) / 10
		}
	}

	return model.SpendingByCategoryReport{
		From:              fromDate,
		To:                toDate,
		TotalExpensePaise: totalExpense,
		Items:             items,
	}, nil
}

func (s *ReportService) MonthlyTrend(ctx context.Context, userID, anchorMonth string, months int) ([]model.MonthlyTrendItem, error) {
	if months == 0 {
		months = 6
	}
	if months != 6 && months != 12 {
		return nil, apperror.BadRequest("INVALID_FILTER", "months must be 6 or 12",
			apperror.FieldError{Field: "months", Message: "must be 6 or 12"})
	}

	if anchorMonth == "" {
		anchorMonth = s.now().UTC().Format(monthLayout)
	}
	_, toDate, _, err := ParseMonth(anchorMonth)
	if err != nil {
		return nil, apperror.BadRequest("INVALID_DATE_RANGE", err.Error())
	}

	endMonthTime, _ := time.Parse(monthLayout, anchorMonth)
	startMonthTime := endMonthTime.AddDate(0, -(months - 1), 0)
	fromDate := startMonthTime.Format(dateLayout)

	byMonth, err := s.repo.MonthlyTotals(ctx, userID, fromDate, toDate)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	items := make([]model.MonthlyTrendItem, 0, months)
	for i := 0; i < months; i++ {
		m := startMonthTime.AddDate(0, i, 0).Format(monthLayout)
		if existing, ok := byMonth[m]; ok {
			items = append(items, existing)
		} else {
			items = append(items, model.MonthlyTrendItem{Month: m})
		}
	}
	return items, nil
}

func (s *ReportService) DailySpending(ctx context.Context, userID, month, from, to string) ([]model.DailySpendingItem, error) {
	fromDate, toDate, err := ResolveDateRange(month, from, to, s.now().UTC())
	if err != nil {
		return nil, apperror.BadRequest("INVALID_DATE_RANGE", err.Error())
	}

	start, _ := ParseDate(fromDate)
	end, _ := ParseDate(toDate)
	if end.Sub(start) > 366*24*time.Hour {
		return nil, apperror.BadRequest("INVALID_DATE_RANGE", "Daily spending range cannot exceed 366 days")
	}

	byDay, err := s.repo.DailySpending(ctx, userID, fromDate, toDate)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	items := make([]model.DailySpendingItem, 0)
	for cur := start; !cur.After(end); cur = cur.AddDate(0, 0, 1) {
		key := cur.Format(dateLayout)
		items = append(items, model.DailySpendingItem{
			Date:        key,
			AmountPaise: byDay[key],
		})
	}
	return items, nil
}

func (s *ReportService) TopExpenses(ctx context.Context, userID, month, from, to string) ([]model.Transaction, error) {
	fromDate, toDate, err := ResolveDateRange(month, from, to, s.now().UTC())
	if err != nil {
		return nil, apperror.BadRequest("INVALID_DATE_RANGE", err.Error())
	}

	items, err := s.repo.TopExpenses(ctx, userID, fromDate, toDate, 5)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func ComputeSavingsRate(incomePaise, expensePaise int64) float64 {
	if incomePaise <= 0 {
		return 0
	}
	net := incomePaise - expensePaise
	return math.Round((float64(net)/float64(incomePaise))*1000) / 10
}
