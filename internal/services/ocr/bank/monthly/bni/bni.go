// Package monthly for BNI Service.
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

type BNIService struct {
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

func NewBNIService() *BNIService {
	return &BNIService{}
}

func (s *BNIService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*:\s*(\d{2}-\w{3}-\d{4})\s*-\s*\d{2}-\w{3}-\d{4}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *BNIService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*:\s*\d{2}-\w{3}-\d{4}\s*-\s*(\d{2}-\w{3}-\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *BNIService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account\s*:\s*(\d+)\s*/`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *BNIService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account\s*:\s*\d+\s*/.*\(([^)]+)\)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *BNIService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account\s*:\s*\d+\s*/\s*(.+?)\s*PT`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("branch not found")
}

func (s *BNIService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Beginning Balance\s*:\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("opening balance not found")
}

func (s *BNIService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Credit\s*:\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *BNIService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Debit\s*:\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *BNIService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Post Date") {
			break
		}
	}

	var currentDesc []string
	var currentDate, currentTime, currentValueDate, currentRef, currentDebit, currentCredit, currentBalance string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Beginning Balance") {
			break
		}
		if strings.Contains(line, "Page") || strings.Contains(line, "TRANSACTION INQUIRY") || strings.Contains(line, "Account Information") {
			// skip next header
			for scanner.Scan() {
				l := strings.TrimSpace(scanner.Text())
				if strings.Contains(l, "Post Date") {
					break
				}
			}
		}
		fields := strings.Fields(line)
		if len(fields) >= 8 && regexp.MustCompile(`^\d+$`).MatchString(fields[0]) {
			// New transaction line
			if currentDate != "" {
				desc := strings.Join(currentDesc, " ")
				desc = regexp.MustCompile(`\s+`).ReplaceAllString(desc, " ")
				desc = regexp.MustCompile(`\s+\d{2}\.\d{2}\.\d{2}\s+BRANCH$`).ReplaceAllString(desc, "")
				desc = strings.TrimSpace(desc)
				tableData = append(tableData, TableData{
					Date:        currentDate,
					Time:        currentTime,
					ValueDate:   currentValueDate,
					Description: desc,
					ReferenceNo: currentRef,
					Debit:       currentDebit,
					Credit:      currentCredit,
					Balance:     currentBalance,
				})
			}

			// Parse new transaction
			if len(fields) >= 8 {
				currentDate = fields[1]
				currentTime = ""
				currentValueDate = ""

				journalIndex := -1
				for i := 2; i < len(fields); i++ {
					if regexp.MustCompile(`^\d+$`).MatchString(fields[i]) {
						journalIndex = i
						break
					}
				}
				if journalIndex == -1 {
					continue
				}

				currentRef = fields[journalIndex]

				// Description starts after Journal No.
				descStart := journalIndex + 1
				descEnd := len(fields) - 3
				if descEnd > descStart {
					currentDesc = []string{strings.Join(fields[descStart:descEnd], " ")}
				} else {
					currentDesc = []string{""}
				}
				currentBalance = fields[len(fields)-1]

				currentDebit = ""
				currentCredit = ""
			}
		} else if len(fields) > 0 && currentDate != "" && !strings.Contains(line, "Page") && !strings.Contains(line, "TRANSACTION INQUIRY") {
			// Continue description
			line = strings.Join(fields, " ")
			line = regexp.MustCompile(`\s+`).ReplaceAllString(line, " ")
			currentDesc = append(currentDesc, line)
		}
	}

	if currentDate != "" {
		desc := strings.Join(currentDesc, " ")
		desc = regexp.MustCompile(`\s+`).ReplaceAllString(desc, " ")
		desc = regexp.MustCompile(`\s+\d{2}\.\d{2}\.\d{2}\s+BRANCH$`).ReplaceAllString(desc, "")
		desc = strings.TrimSpace(desc)
		tableData = append(tableData, TableData{
			Date:        currentDate,
			Time:        currentTime,
			ValueDate:   currentValueDate,
			Description: desc,
			ReferenceNo: currentRef,
			Debit:       currentDebit,
			Credit:      currentCredit,
			Balance:     currentBalance,
		})
	}
	return tableData, nil
}

func (s *BNIService) ParseBNIStatement(inpText string) (*BNIService, error) {
	statement := NewBNIService()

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

	TableData, err := statement.GetTableData(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get TableData: %w", err)
	}
	statement.TableData = TableData

	statement.CreditNo = ""
	statement.DebitNo = ""

	statement.ClosingBalance = ""

	return statement, nil
}

func parseAmount(s string) string {
	return strings.TrimSpace(s)
}
