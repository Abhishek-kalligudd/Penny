package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"penny/internal/model"
)

func TestCalculateBudgetProgress(t *testing.T) {
	cases := []struct {
		name           string
		limitPaise     int64
		spentPaise     int64
		wantRemaining  int64
		wantPercent    float64
		wantStatus     model.BudgetStatus
	}{
		{
			name:          "79 percent is ok",
			limitPaise:    10000,
			spentPaise:    7900,
			wantRemaining: 2100,
			wantPercent:   79,
			wantStatus:    model.BudgetStatusOK,
		},
		{
			name:          "80 percent is warning",
			limitPaise:    10000,
			spentPaise:    8000,
			wantRemaining: 2000,
			wantPercent:   80,
			wantStatus:    model.BudgetStatusWarning,
		},
		{
			name:          "99 percent is warning",
			limitPaise:    10000,
			spentPaise:    9900,
			wantRemaining: 100,
			wantPercent:   99,
			wantStatus:    model.BudgetStatusWarning,
		},
		{
			name:          "100 percent is over",
			limitPaise:    10000,
			spentPaise:    10000,
			wantRemaining: 0,
			wantPercent:   100,
			wantStatus:    model.BudgetStatusOver,
		},
		{
			name:          "150 percent is over",
			limitPaise:    10000,
			spentPaise:    15000,
			wantRemaining: -5000,
			wantPercent:   150,
			wantStatus:    model.BudgetStatusOver,
		},
		{
			name:          "zero limit with zero spent is ok",
			limitPaise:    0,
			spentPaise:    0,
			wantRemaining: 0,
			wantPercent:   0,
			wantStatus:    model.BudgetStatusOK,
		},
		{
			name:          "zero limit with positive spent is over",
			limitPaise:    0,
			spentPaise:    500,
			wantRemaining: -500,
			wantPercent:   100,
			wantStatus:    model.BudgetStatusOver,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rem, pct, status := CalculateBudgetProgress(tc.limitPaise, tc.spentPaise)
			require.Equal(t, tc.wantRemaining, rem)
			require.Equal(t, tc.wantPercent, pct)
			require.Equal(t, tc.wantStatus, status)
		})
	}
}
