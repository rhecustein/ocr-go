// Package monthly for CIMB Service.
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

type CIMBService struct {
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

func NewCIMBService() *CIMBService {
	return &CIMBService{}
}

func (s *CIMBService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*:\s*(\d{2}-\w{3}-\d{4})\s*-\s*\d{2}-\w{3}-\d{4}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *CIMBService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Period\s*:\s*\d{2}-\w{3}-\d{4}\s*-\s*(\d{2}-\w{3}-\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *CIMBService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account Number\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *CIMBService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Currency\s+(\w+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *CIMBService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account Name\s+(.+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("account name not found")
}

func (s *CIMBService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	return "", nil
}

func (s *CIMBService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Credit\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *CIMBService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Debit\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *CIMBService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Post Date") && strings.Contains(line, "Eff Date") {
			break
		}
	}

	var currentDesc []string
	var currentDate, currentTime, currentValueDate, currentRef, currentDebit, currentCredit, currentBalance string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Page") {
			break
		}
		if strings.Contains(line, "Page") {
			// skip next header
			for scanner.Scan() {
				l := strings.TrimSpace(scanner.Text())
				if strings.Contains(l, "Post Date") {
					break
				}
			}
		}
		fields := strings.Fields(line)
		if len(fields) >= 9 && regexp.MustCompile(`^\d+$`).MatchString(fields[0]) {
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
			if len(fields) >= 9 {
				currentDate = fields[1]
				currentTime = fields[2]
				currentValueDate = ""

				var debitIdx, creditIdx, balanceIdx int
				for i := len(fields) - 1; i >= 0; i-- {
					if regexp.MustCompile(`^\d{1,3}(,\d{3})*\.\d{2}$`).MatchString(fields[i]) {
						if balanceIdx == 0 {
							balanceIdx = i
						} else if creditIdx == 0 {
							creditIdx = i
						} else if debitIdx == 0 {
							debitIdx = i
							break
						}
					}
				}

				descStart := 3
				descEnd := debitIdx
				if descEnd > descStart {
					currentDesc = []string{strings.Join(fields[descStart:descEnd], " ")}
				} else {
					currentDesc = []string{""}
				}

				currentDebit = fields[debitIdx]
				currentCredit = fields[creditIdx]
				currentBalance = fields[balanceIdx]
				currentRef = fields[len(fields)-1]
			}
		} else if len(fields) > 0 && currentDate != "" && !strings.Contains(line, "Page") && !strings.Contains(line, "Account Number") {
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

func (s *CIMBService) ParseCIMBStatement(inpText string) (*CIMBService, error) {
	statement := NewCIMBService()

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
