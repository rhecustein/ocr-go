// Package monthly for DKI Service.
//
// Author: selene466
// Copyright (c) 2025 selene466
// MIT License - https://mit-license.org
// Codeberg - https://codeberg.org/AutobotWS/GO-KFD-OCR
package monthly

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

func TestGetTableData(t *testing.T) {
	// Read the test data
	file, err := os.Open("/home/selene/DEV/BINTANG/GO-KFD-OCR/dummy/output_dki_test.txt")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	service := &DKIService{}
	tableData, err := service.GetTableData(scanner)
	if err != nil {
		t.Fatalf("GetTableData failed: %v", err)
	}

	// Check if have some data
	if len(tableData) == 0 {
		t.Error("Expected some table data, got none")
	}

	// Check the first transaction
	if len(tableData) > 0 {
		first := tableData[0]
		expectedDate := "Jan 01, 2024"
		if first.Date != expectedDate {
			t.Errorf("Expected date %s, got %s", expectedDate, first.Date)
		}
		expectedValueDate := ""
		if first.ValueDate != expectedValueDate {
			t.Errorf("Expected value date %s, got %s", expectedValueDate, first.ValueDate)
		}
		if !strings.Contains(first.Description, "PEMBEBANAN BIAYA") {
			t.Errorf("Expected description to contain 'PEMBEBANAN BIAYA', got %s", first.Description)
		}
		expectedDebit := "25,000.00"
		if first.Debit != expectedDebit {
			t.Errorf("Expected debit %s, got %s", expectedDebit, first.Debit)
		}
		expectedBalance := "41,925.00"
		if first.Balance != expectedBalance {
			t.Errorf("Expected balance %s, got %s", expectedBalance, first.Balance)
		}
	}

	// Check not zero
	t.Logf("Parsed %d transactions", len(tableData))
}
