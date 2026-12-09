package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComputeSavingsRate(t *testing.T) {
	cases := []struct {
		name         string
		incomePaise  int64
		expensePaise int64
		want         float64
	}{
		{name: "zero income", incomePaise: 0, expensePaise: 5000, want: 0},
		{name: "zero income and zero expense", incomePaise: 0, expensePaise: 0, want: 0},
		{name: "positive savings", incomePaise: 100000, expensePaise: 40000, want: 60},
		{name: "overspent negative rate", incomePaise: 50000, expensePaise: 75000, want: -50},
		{name: "fractional rate", incomePaise: 30000, expensePaise: 10000, want: 66.7},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ComputeSavingsRate(tc.incomePaise, tc.expensePaise))
		})
	}
}
