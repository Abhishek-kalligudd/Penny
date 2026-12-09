package service

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"penny/internal/apperror"
	"penny/internal/model"
	"penny/internal/repository"
)

type ExportService struct {
	txRepo *repository.TransactionRepository
}

func NewExportService(txRepo *repository.TransactionRepository) *ExportService {
	return &ExportService{txRepo: txRepo}
}

func (s *ExportService) ExportTransactionsCSV(ctx context.Context, filter model.TransactionFilter, w io.Writer, onBeforeWrite func()) error {
	normalized, err := NormalizeTransactionFilter(filter)
	if err != nil {
		return err
	}

	rows, err := s.txRepo.ListAllForExport(ctx, normalized)
	if err != nil {
		return apperror.Internal(err)
	}
	defer rows.Close()

	if onBeforeWrite != nil {
		onBeforeWrite()
	}

	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"date", "type", "category", "amount", "note"}); err != nil {
		return fmt.Errorf("write csv header: %w", err)
	}

	count := 0
	for rows.Next() {
		var occurredOn, txType, categoryName, note string
		var amountPaise int64
		if err := rows.Scan(&occurredOn, &txType, &categoryName, &amountPaise, &note); err != nil {
			return fmt.Errorf("scan export row: %w", err)
		}

		record := []string{
			EscapeCSVCell(occurredOn),
			EscapeCSVCell(txType),
			EscapeCSVCell(categoryName),
			EscapeCSVCell(FormatPaiseToRupees(amountPaise)),
			EscapeCSVCell(note),
		}
		if err := cw.Write(record); err != nil {
			return fmt.Errorf("write csv row: %w", err)
		}
		count++
		if count%100 == 0 {
			cw.Flush()
			if err := cw.Error(); err != nil {
				return fmt.Errorf("flush csv: %w", err)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate export rows: %w", err)
	}

	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("flush csv: %w", err)
	}
	return nil
}

func FormatPaiseToRupees(paise int64) string {
	sign := ""
	if paise < 0 {
		sign = "-"
		paise = -paise
	}
	return fmt.Sprintf("%s%d.%02d", sign, paise/100, paise%100)
}

func EscapeCSVCell(cell string) string {
	if cell == "" {
		return cell
	}
	if strings.HasPrefix(cell, "=") ||
		strings.HasPrefix(cell, "+") ||
		strings.HasPrefix(cell, "-") ||
		strings.HasPrefix(cell, "@") ||
		strings.HasPrefix(cell, "\t") ||
		strings.HasPrefix(cell, "\r") {
		return "'" + cell
	}
	return cell
}
