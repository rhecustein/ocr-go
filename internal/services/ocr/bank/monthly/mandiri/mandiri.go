// Package monthly for Mandiri Service.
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

var timeRegex = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}$`)

type MandiriService struct {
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

func NewMandiriService() *MandiriService {
	return &MandiriService{}
}

func (s *MandiriService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Periode\s*:\s*From\s*(\d{2}\s+\w+\s+\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *MandiriService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`To\s*(\d{2}\s+\w+\s+\d{4})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *MandiriService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Account No\s*:\s*(\S+\s+IDR\s+[\w\s]+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *MandiriService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Currency\s*:\s*(\w+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *MandiriService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Branch\s*:\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("branch not found")
}

func (s *MandiriService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Opening Balance\s*:\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("opening balance not found")
}

func (s *MandiriService) GetCreditNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`No of Credit\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("no of credit not found")
}

func (s *MandiriService) GetDebitNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`No of Debit\s*(\d+)`)
	var previousLine string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
		if line == "No of Debit" && regexp.MustCompile(`^\d+$`).MatchString(previousLine) {
			return previousLine, nil
		}
		previousLine = line
	}

	return "", fmt.Errorf("no of debit not found")
}

func (s *MandiriService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Amount Credited\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *MandiriService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Amount Debited\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *MandiriService) GetClosingBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Closing Balance\s*([\d,]+\.\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return parseAmount(matches[1]), nil
		}
	}
	return "", fmt.Errorf("closing balance not found")
}

func (s *MandiriService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Date & Time") {
			break
		}
	}

	var currentDesc []string
	var currentDate, currentTime, currentValueDate, currentRef, currentDebit, currentCredit, currentBalance string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "No of Credit") {
			break
		}
		if strings.Contains(line, "Page") || strings.Contains(line, "Rekening Koran") {
			// skip next Date & Time
			for scanner.Scan() {
				l := strings.TrimSpace(scanner.Text())
				if strings.Contains(l, "Date & Time") {
					break
				}
			}
		}
		fields := strings.Fields(line)
		if len(fields) >= 7 && regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`).MatchString(fields[0]) {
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

			currentDate = fields[0]
			currentTime = ""
			currentValueDate = fields[1]
			var descPart string
			if len(fields) >= 11 {
				descPart = strings.Join(fields[2:len(fields)-6], " ")
				currentRef = strings.Join(fields[len(fields)-6:len(fields)-3], " ")
			} else {
				descPart = strings.Join(fields[2:len(fields)-4], " ")
				currentRef = fields[len(fields)-4]
			}
			currentDesc = []string{descPart}
			currentDebit = fields[len(fields)-3]
			currentCredit = fields[len(fields)-2]
			currentBalance = fields[len(fields)-1]
		} else if !strings.Contains(line, "Page") && !strings.Contains(line, "Rekening Koran") {
			// continue page
			if len(fields) > 0 && timeRegex.MatchString(fields[0]) {
				currentTime = fields[0]
				line = strings.Join(fields[1:], " ")
			} else {
				line = strings.Join(fields, " ")
			}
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

func (s *MandiriService) ParseMandiriStatement(inpText string) (*MandiriService, error) {
	statement := NewMandiriService()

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
