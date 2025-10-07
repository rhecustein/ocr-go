// Package monthly for Mandiri Service.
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
	file, err := os.Open("/home/selene/DEV/BINTANG/GO-KFD-OCR/tmp/output_test.txt")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	service := &MandiriService{}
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
		expectedDate := "01/01/2024"
		if first.Date != expectedDate {
			t.Errorf("Expected date %s, got %s", expectedDate, first.Date)
		}
		expectedValueDate := "01/01/2024"
		if first.ValueDate != expectedValueDate {
			t.Errorf("Expected value date %s, got %s", expectedValueDate, first.ValueDate)
		}
		if !strings.Contains(first.Description, "apotik") {
			t.Errorf("Expected description to contain 'apotik', got %s", first.Description)
		}
		expectedRef := "-"
		if first.ReferenceNo != expectedRef {
			t.Errorf("Expected ref %s, got %s", expectedRef, first.ReferenceNo)
		}
		expectedDebit := "0.00"
		if first.Debit != expectedDebit {
			t.Errorf("Expected debit %s, got %s", expectedDebit, first.Debit)
		}
		expectedCredit := "184,375.00"
		if first.Credit != expectedCredit {
			t.Errorf("Expected credit %s, got %s", expectedCredit, first.Credit)
		}
		expectedBalance := "1,268,088.05"
		if first.Balance != expectedBalance {
			t.Errorf("Expected balance %s, got %s", expectedBalance, first.Balance)
		}
		expectedTime := "02:32:46"
		if first.Time != expectedTime {
			t.Errorf("Expected time %s, got %s", expectedTime, first.Time)
		}
	}

	// Check not zero
	t.Logf("Parsed %d transactions", len(tableData))
}
