// Package monthly for CIMB Service.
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
	file, err := os.Open("/home/selene/DEV/BINTANG/GO-KFD-OCR/dummy/output_cimb_test.txt")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	service := &CIMBService{}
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
		expectedDate := "01/31/24"
		if first.Date != expectedDate {
			t.Errorf("Expected date %s, got %s", expectedDate, first.Date)
		}
		expectedValueDate := "01/31/24"
		if first.ValueDate != expectedValueDate {
			t.Errorf("Expected value date %s, got %s", expectedValueDate, first.ValueDate)
		}
		if !strings.Contains(first.Description, "ATM Prima Purchase QR D 019712") {
			t.Errorf("Expected description to contain 'ATM Prima Purchase QR D 019712', got %s", first.Description)
		}
		expectedCredit := "4,934.22"
		if first.Credit != expectedCredit {
			t.Errorf("Expected credit %s, got %s", expectedCredit, first.Credit)
		}
		expectedBalance := "7,378,776.86"
		if first.Balance != expectedBalance {
			t.Errorf("Expected balance %s, got %s", expectedBalance, first.Balance)
		}
	}

	// Check not zero
	t.Logf("Parsed %d transactions", len(tableData))
}
