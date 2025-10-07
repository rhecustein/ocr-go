// Package monthly for BCA Service.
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

func TestGetPeriodFrom(t *testing.T) {
	testData := "Periode          01/01/2024 - 31/01/2024"
	scanner := bufio.NewScanner(strings.NewReader(testData))
	service := &BCAService{}
	periodFrom, err := service.GetPeriodFrom(scanner)
	if err != nil {
		t.Fatalf("GetPeriodFrom failed: %v", err)
	}
	expected := "01/01/2024"
	if periodFrom != expected {
		t.Errorf("Expected period from %s, got %s", expected, periodFrom)
	}
}

func TestGetPeriodTo(t *testing.T) {
	testData := "Periode          01/01/2024 - 31/01/2024"
	scanner := bufio.NewScanner(strings.NewReader(testData))
	service := &BCAService{}
	periodTo, err := service.GetPeriodTo(scanner)
	if err != nil {
		t.Fatalf("GetPeriodTo failed: %v", err)
	}
	expected := "31/01/2024"
	if periodTo != expected {
		t.Errorf("Expected period to %s, got %s", expected, periodTo)
	}
}

func TestGetTableData(t *testing.T) {
	// Read the test data
	file, err := os.Open("/home/selene/DEV/BINTANG/GO-KFD-OCR/dummy/output_bca_test.txt")
	if err != nil {
		t.Fatalf("Failed to open test file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	service := &BCAService{}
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
		expectedDate := "01/01"
		if first.Date != expectedDate {
			t.Errorf("Expected date %s, got %s", expectedDate, first.Date)
		}
		if !strings.Contains(first.Description, "KR OTOMATIS") {
			t.Errorf("Expected description to contain 'KR OTOMATIS', got %s", first.Description)
		}
		expectedCredit := "1,442,224.43"
		if first.Credit != expectedCredit {
			t.Errorf("Expected credit %s, got %s", expectedCredit, first.Credit)
		}
		expectedBalance := "411,150,149.39"
		if first.Balance != expectedBalance {
			t.Errorf("Expected balance %s, got %s", expectedBalance, first.Balance)
		}
	}

	// Check not zero
	t.Logf("Parsed %d transactions", len(tableData))
}
