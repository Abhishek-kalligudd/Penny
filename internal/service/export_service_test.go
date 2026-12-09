package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEscapeCSVCell(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "equals prefix", input: "=SUM(A1:A2)", want: "'=SUM(A1:A2)"},
		{name: "plus prefix", input: "+1234", want: "'+1234"},
		{name: "minus prefix", input: "-cmd|calc", want: "'-cmd|calc"},
		{name: "at prefix", input: "@HYPERLINK", want: "'@HYPERLINK"},
		{name: "normal note", input: "Swiggy lunch + dessert", want: "Swiggy lunch + dessert"},
		{name: "empty string", input: "", want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, EscapeCSVCell(tc.input))
		})
	}
}

func TestFormatPaiseToRupees(t *testing.T) {
	cases := []struct {
		name  string
		paise int64
		want  string
	}{
		{name: "zero", paise: 0, want: "0.00"},
		{name: "single digit paise", paise: 5, want: "0.05"},
		{name: "whole rupees", paise: 15000, want: "150.00"},
		{name: "rupees and paise", paise: 123456, want: "1234.56"},
		{name: "negative", paise: -450, want: "-4.50"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, FormatPaiseToRupees(tc.paise))
		})
	}
}
