// Package monthly for DKI Service.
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

type DKIService struct {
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

func NewDKIService() *DKIService {
	return &DKIService{}
}

func (s *DKIService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*(\d{2}\s\w{3}\s\d{4})\s*-\s*\d{2}\s\w{3}\s\d{4}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *DKIService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*\d{2}\s\w{3}\s\d{4}\s*-\s*(\d{2}\s\w{3}\s\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *DKIService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account No\s*(\d+)\s*IDR`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *DKIService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account No\s*\d+\s*(IDR)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *DKIService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Branch\s*(.+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("branch not found")
}

func (s *DKIService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Opening Balance\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("opening balance not found")
}

func (s *DKIService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Amount Credited\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *DKIService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Amount Debited\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *DKIService) GetCreditNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`No of Credit\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("credit no not found")
}

func (s *DKIService) GetDebitNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`No of Debit\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("debit no not found")
}

func (s *DKIService) GetClosingBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Closing Balance\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("closing balance not found")
}

func (s *DKIService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Posting Date") {
			break
		}
	}

	var currentDesc []string
	var currentDate, currentTime, currentRef, currentDebit, currentCredit, currentBalance string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "No of Debit") {
			break
		}
		if strings.Contains(line, "Jan") || strings.Contains(line, "Feb") || strings.Contains(line, "Mar") || strings.Contains(line, "Apr") || strings.Contains(line, "May") || strings.Contains(line, "Jun") || strings.Contains(line, "Jul") || strings.Contains(line, "Aug") || strings.Contains(line, "Sep") || strings.Contains(line, "Oct") || strings.Contains(line, "Nov") || strings.Contains(line, "Dec") {
			// New transaction line
			if currentDate != "" {
				desc := strings.Join(currentDesc, " ")
				desc = regexp.MustCompile(`\s+`).ReplaceAllString(desc, " ")
				tableData = append(tableData, TableData{
					Date:        currentDate,
					Time:        currentTime,
					ValueDate:   "",
					Description: desc,
					ReferenceNo: currentRef,
					Debit:       currentDebit,
					Credit:      currentCredit,
					Balance:     currentBalance,
				})
			}

			// Parse new transaction using regex
			re := regexp.MustCompile(`(\w{3}\s\d{2},\s\d{4})\s(\d{2}:)\s+(.+?)\s+(\d+)\s+([\d,]+\.\d{2})\s+([\d,]+\.\d{2})\s+([\d,]+\.\d{2})`)
			if matches := re.FindStringSubmatch(line); len(matches) == 8 {
				currentDate = matches[1]
				currentTime = matches[2]
				currentDesc = []string{matches[3]}
				currentRef = matches[4]
				currentDebit = matches[5]
				currentCredit = matches[6]
				currentBalance = matches[7]
			}
		} else if len(strings.TrimSpace(line)) > 0 && currentDate != "" {
			// Check if line starts with time continuation
			if strings.Contains(line, ":") && strings.Contains(line, "WIB") {
				// Split time and description
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					timePart := parts[0] + " " + parts[1]
					currentTime += timePart
					if len(parts) > 2 {
						descPart := strings.Join(parts[2:], " ")
						currentDesc = append(currentDesc, descPart)
					}
				}
			} else {
				// Continue description
				currentDesc = append(currentDesc, line)
			}
		}
	}

	if currentDate != "" {
		desc := strings.Join(currentDesc, " ")
		desc = regexp.MustCompile(`\s+`).ReplaceAllString(desc, " ")
		tableData = append(tableData, TableData{
			Date:        currentDate,
			Time:        currentTime,
			ValueDate:   "",
			Description: desc,
			ReferenceNo: currentRef,
			Debit:       currentDebit,
			Credit:      currentCredit,
			Balance:     currentBalance,
		})
	}
	return tableData, nil
}

func (s *DKIService) ParseDKIStatement(inpText string) (*DKIService, error) {
	statement := NewDKIService()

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

	CreditNo, err := statement.GetCreditNo(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get CreditNo: %w", err)
	}
	statement.CreditNo = CreditNo

	DebitNo, err := statement.GetDebitNo(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get DebitNo: %w", err)
	}
	statement.DebitNo = DebitNo

	ClosingBalance, err := statement.GetClosingBalance(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get ClosingBalance: %w", err)
	}
	statement.ClosingBalance = ClosingBalance

	TableData, err := statement.GetTableData(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get TableData: %w", err)
	}
	statement.TableData = TableData

	return statement, nil
}

func parseAmount(s string) string {
	return strings.TrimSpace(s)
}
