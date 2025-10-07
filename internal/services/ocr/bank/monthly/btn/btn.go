// Package monthly for BTN Service.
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

type BTNService struct {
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

func NewBTNService() *BTNService {
	return &BTNService{}
}

func (s *BTNService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*:\s*(\d{2}-\w{3}-\d{4})\s*-\s*\d{2}-\w{3}-\d{4}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *BTNService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*:\s*\d{2}-\w{3}-\d{4}\s*-\s*(\d{2}-\w{3}-\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *BTNService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account\s*:\s*(\d+)\s*-`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *BTNService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Starting Balance\s*:\s*(\w+)\s+[\d,]+\.\d{2}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *BTNService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account Organization Unit\s*:\s*(.+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("branch not found")
}

func (s *BTNService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Starting Balance\s*:\s*\w+\s+([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("opening balance not found")
}

func (s *BTNService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total\s+([\d,]+\.\d{2})\s+[\d,]+\.\d{2}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *BTNService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total\s+[\d,]+\.\d{2}\s+([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *BTNService) GetClosingBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Ending Balance\s*:\s*\w+\s+([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("closing balance not found")
}

func (s *BTNService) GetCreditNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Transaction Credit\s*:\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("credit no not found")
}

func (s *BTNService) GetDebitNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Transaction Debit\s*:\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("debit no not found")
}

func (s *BTNService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Posting Date") {
			break
		}
	}

	var currentDesc []string
	var currentDate, currentTime, currentValueDate, currentRef, currentDebit, currentCredit, currentBalance string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Total") {
			break
		}
		if strings.Contains(line, "Page") || strings.Contains(line, "Transaction History") {
			// skip next header
			for scanner.Scan() {
				l := strings.TrimSpace(scanner.Text())
				if strings.Contains(l, "Posting Date") {
					break
				}
			}
		}
		fields := strings.Fields(line)
		if len(fields) >= 10 && regexp.MustCompile(`^\d+$`).MatchString(fields[0]) {
			// New transaction line
			if currentDate != "" {
				desc := strings.Join(currentDesc, " ")
				desc = regexp.MustCompile(`\s+`).ReplaceAllString(desc, " ")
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
			if len(fields) >= 10 {
				currentDate = fields[1]
				currentTime = fields[2]
				currentValueDate = ""

				amountPositions := []int{}
				for i := len(fields) - 1; i >= 4 && len(amountPositions) < 3; i-- {
					if regexp.MustCompile(`^[\d,]+\.\d{2}$`).MatchString(fields[i]) {
						amountPositions = append([]int{i}, amountPositions...)
					}
				}

				if len(amountPositions) >= 3 {
					currentDebit = parseAmount(fields[amountPositions[0]])
					currentCredit = parseAmount(fields[amountPositions[1]])
					currentBalance = parseAmount(fields[amountPositions[2]])

					descStart := 4
					descEnd := amountPositions[0]
					if descEnd > descStart {
						currentDesc = []string{strings.Join(fields[descStart:descEnd], " ")}
					} else {
						currentDesc = []string{""}
					}

					refStart := amountPositions[2] + 1
					if refStart < len(fields) {
						currentRef = strings.Join(fields[refStart:], " ")
					} else {
						currentRef = ""
					}
				} else {
					currentDebit = parseAmount(fields[len(fields)-4])
					currentCredit = parseAmount(fields[len(fields)-3])
					currentBalance = parseAmount(fields[len(fields)-2])
					currentRef = strings.Join(fields[len(fields)-1:], " ")
					descStart := 4
					descEnd := len(fields) - 4
					if descEnd > descStart {
						currentDesc = []string{strings.Join(fields[descStart:descEnd], " ")}
					} else {
						currentDesc = []string{""}
					}
				}
			}
		} else if len(fields) > 0 && currentDate != "" && !strings.Contains(line, "Page") && !strings.Contains(line, "Transaction History") {
			// Continue description
			line = strings.Join(fields, " ")
			line = regexp.MustCompile(`\s+`).ReplaceAllString(line, " ")
			currentDesc = append(currentDesc, line)
		}
	}

	if currentDate != "" {
		desc := strings.Join(currentDesc, " ")
		desc = regexp.MustCompile(`\s+`).ReplaceAllString(desc, " ")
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

func (s *BTNService) ParseBTNStatement(inpText string) (*BTNService, error) {
	statement := NewBTNService()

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

	ClosingBalance, err := statement.GetClosingBalance(bufio.NewScanner(strings.NewReader(inpText)))
	if err != nil {
		return nil, fmt.Errorf("failed to get ClosingBalance: %w", err)
	}
	statement.ClosingBalance = ClosingBalance

	return statement, nil
}

func parseAmount(s string) string {
	if s == "" {
		return "0.00"
	}
	return strings.TrimSpace(s)
}
