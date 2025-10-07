// Package monthly for BCA Service.
//
// Author: selene466
// Copyright (c) 2025 selene466
// MIT License - https://mit-license.org
// Codeberg - https://codeberg.org/AutobotWS/GO-KFD-OCR
package monthly

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

type BCAService struct {
	PeriodFrom          string
	PeriodTo            string
	AccountNo           string
	Currency            string
	Branch              string
	OpeningBalance      string
	CreditNo            string
	DebitNo             string
	TotalAmountCredited string
	TotalAmountDebited  string
	ClosingBalance      string
	TableData           []TableData
}

type TableData struct {
	Date        string
	Time        string
	ValueDate   string
	Description string
	ReferenceNo string
	Debit       string
	Credit      string
	Balance     string
}

func NewBCAService() *BCAService {
	return &BCAService{}
}

func (s *BCAService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Periode\s+(\d{2}/\d{2}/\d{4})\s*-\s*\d{2}/\d{2}/\d{4}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *BCAService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Periode\s*\d{2}/\d{2}/\d{4}\s*-\s*(\d{2}/\d{2}/\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *BCAService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`No\. rekening\s+(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *BCAService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Kode Mata Uang(\w+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *BCAService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Nama\s+(.+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("branch not found")
}

func (s *BCAService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Saldo Awal\s+(\d{1,3}(?:,\d{3})*(?:\.\d{2})?)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("opening balance not found")
}

func (s *BCAService) GetClosingBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Saldo Akhir\s+(\d{1,3}(?:,\d{3})*(?:\.\d{2})?)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("closing balance not found")
}

func (s *BCAService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Mutasi Kredit\s+(\d{1,3}(?:,\d{3})*(?:\.\d{2})?)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *BCAService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Mutasi Debet\s+(\d{1,3}(?:,\d{3})*(?:\.\d{2})?)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *BCAService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Tanggal Transaksi") {
			break
		}
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.TrimSpace(line) == "" || strings.Contains(line, "Page") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && regexp.MustCompile(`^\d{2}/\d{2}$`).MatchString(fields[0]) {
			// New transaction line
			date := fields[0]
			// Skip to find the amount and CR/DB
			var descParts []string
			var amount, crdb, balance string
			foundAmount := false
			for i := 1; i < len(fields); i++ {
				if regexp.MustCompile(`^\d{4}$`).MatchString(fields[i]) && i+2 < len(fields) {
					// Branch code
					amount = fields[i+1]
					crdb = fields[i+2]
					balance = fields[len(fields)-1]
					foundAmount = true
					descParts = fields[1:i]
					break
				}
			}
			if !foundAmount {
				if len(fields) >= 4 {
					descParts = fields[1 : len(fields)-3]
					amount = fields[len(fields)-3]
					crdb = fields[len(fields)-2]
					balance = fields[len(fields)-1]
					foundAmount = true
				} else {
					continue
				}
			}
			desc := strings.Join(descParts, " ")
			desc = strings.TrimSpace(desc)

			var debit, credit string
			if crdb == "CR" {
				credit = amount
			} else if crdb == "DB" {
				debit = amount
			}

			tableData = append(tableData, TableData{
				Date:        date,
				Time:        "",
				ValueDate:   "",
				Description: desc,
				ReferenceNo: "",
				Debit:       debit,
				Credit:      credit,
				Balance:     balance,
			})
		} else if len(tableData) > 0 && !strings.Contains(line, "Tanggal Transaksi") && !strings.Contains(line, "Saldo Awal") && !strings.Contains(line, "Mutasi") && !strings.Contains(line, "Saldo Akhir") {
			// Continuation of description
			last := &tableData[len(tableData)-1]
			last.Description += " " + strings.TrimSpace(line)
		}
	}
	return tableData, nil
}

func (s *BCAService) ParseBCAStatement(inpText string) (*BCAService, error) {
	statement := NewBCAService()

	PeriodFrom, err := statement.GetPeriodFrom(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get PeriodFrom: %w", err)
	}
	statement.PeriodFrom = PeriodFrom

	PeriodTo, err := statement.GetPeriodTo(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get PeriodTo: %w", err)
	}
	statement.PeriodTo = PeriodTo

	AccountNo, err := statement.GetAccountNo(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get AccountNo: %w", err)
	}
	statement.AccountNo = AccountNo

	Currency, err := statement.GetCurrency(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get Currency: %w", err)
	}
	statement.Currency = Currency

	Branch, err := statement.GetBranch(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get Branch: %w", err)
	}
	statement.Branch = Branch

	OpeningBalance, err := statement.GetOpeningBalance(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get OpeningBalance: %w", err)
	}
	statement.OpeningBalance = OpeningBalance

	TableData, err := statement.GetTableData(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get TableData: %w", err)
	}
	statement.TableData = TableData

	ClosingBalance, err := statement.GetClosingBalance(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get ClosingBalance: %w", err)
	}
	statement.ClosingBalance = ClosingBalance

	TotalAmountCredited, err := statement.GetTotalAmountCredited(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get TotalAmountCredited: %w", err)
	}
	statement.TotalAmountCredited = TotalAmountCredited

	TotalAmountDebited, err := statement.GetTotalAmountDebited(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get TotalAmountDebited: %w", err)
	}
	statement.TotalAmountDebited = TotalAmountDebited

	statement.CreditNo = ""
	statement.DebitNo = ""

	return statement, nil
}
