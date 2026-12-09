package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseMonth(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantFrom string
		wantTo   string
		wantDays int
		wantErr  bool
	}{
		{name: "standard month", input: "2026-12", wantFrom: "2026-12-01", wantTo: "2026-12-31", wantDays: 31},
		{name: "february non-leap", input: "2026-02", wantFrom: "2026-02-01", wantTo: "2026-02-28", wantDays: 28},
		{name: "february leap", input: "2024-02", wantFrom: "2024-02-01", wantTo: "2024-02-29", wantDays: 29},
		{name: "invalid month", input: "2026-13", wantErr: true},
		{name: "invalid format", input: "12-2026", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from, to, days, err := ParseMonth(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantFrom, from)
			require.Equal(t, tc.wantTo, to)
			require.Equal(t, tc.wantDays, days)
		})
	}
}

func TestValidateOccurredOn(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		date    string
		wantErr bool
	}{
		{name: "today", date: "2026-12-10"},
		{name: "past date", date: "2020-01-15"},
		{name: "exactly 1 year future", date: "2027-12-10"},
		{name: "more than 1 year future", date: "2027-12-11", wantErr: true},
		{name: "invalid date", date: "2026-02-30", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateOccurredOn(tc.date, now)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestResolveDateRange(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name     string
		month    string
		from     string
		to       string
		wantFrom string
		wantTo   string
		wantErr  bool
	}{
		{name: "defaults to current month", wantFrom: "2026-12-01", wantTo: "2026-12-31"},
		{name: "explicit month", month: "2026-10", wantFrom: "2026-10-01", wantTo: "2026-10-31"},
		{name: "explicit range", from: "2026-10-05", to: "2026-11-15", wantFrom: "2026-10-05", wantTo: "2026-11-15"},
		{name: "both month and range", month: "2026-10", from: "2026-10-01", to: "2026-10-10", wantErr: true},
		{name: "missing to", from: "2026-10-01", wantErr: true},
		{name: "from after to", from: "2026-10-20", to: "2026-10-10", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, to, err := ResolveDateRange(tc.month, tc.from, tc.to, now)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantFrom, f)
			require.Equal(t, tc.wantTo, to)
		})
	}
}
