// Package monthly for BRI Service.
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

type BRIService struct {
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

func NewBRIService() *BRIService {
	return &BRIService{}
}

func (s *BRIService) GetPeriodFrom(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Periode Transaksi\s*:\s*(\d{2}/\d{2}/\d{2})\s*-\s*\d{2}/\d{2}/\d{2}`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period from not found")
}

func (s *BRIService) GetPeriodTo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Periode Transaksi\s*:\s*\d{2}/\d{2}/\d{2}\s*-\s*(\d{2}/\d{2}/\d{2})`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("period to not found")
}

func (s *BRIService) GetAccountNo(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`No\. Rekening\s*:\s*(\d+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("account no not found")
}

func (s *BRIService) GetCurrency(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Valuta\s*:\s*(\w+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return matches[1], nil
		}
	}
	return "", fmt.Errorf("currency not found")
}

func (s *BRIService) GetBranch(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Unit Kerja\s*:\s*(.+)`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if matches := re.FindStringSubmatch(line); matches != nil {
			return strings.TrimSpace(matches[1]), nil
		}
	}
	return "", fmt.Errorf("branch not found")
}

func (s *BRIService) GetOpeningBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Saldo Awal`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if re.MatchString(line) {
			// Skip the "Opening Balance" line
			if scanner.Scan() {
				// Next line should contain the amounts
				if scanner.Scan() {
					nextLine := strings.TrimSpace(scanner.Text())
					amountRe := regexp.MustCompile(`([\d,]+\.\d{2})`)
					matches := amountRe.FindAllStringSubmatch(nextLine, -1)
					if len(matches) >= 1 {
						return parseAmount(matches[0][1]), nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("opening balance not found")
}

func (s *BRIService) GetCreditNo(scanner *bufio.Scanner) (string, error) {
	// Count credit transactions from table data
	tableData, err := s.GetTableData(bufio.NewScanner(strings.NewReader("")))
	if err != nil {
		return "", err
	}
	count := 0
	for _, data := range tableData {
		if data.Credit != "0.00" && data.Credit != "" {
			count++
		}
	}
	return fmt.Sprintf("%d", count), nil
}

func (s *BRIService) GetDebitNo(scanner *bufio.Scanner) (string, error) {
	// Count debit transactions from table data
	tableData, err := s.GetTableData(bufio.NewScanner(strings.NewReader("")))
	if err != nil {
		return "", err
	}
	count := 0
	for _, data := range tableData {
		if data.Debit != "0.00" && data.Debit != "" {
			count++
		}
	}
	return fmt.Sprintf("%d", count), nil
}

func (s *BRIService) GetTotalAmountCredited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Transaksi Kredit`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if re.MatchString(line) {
			// Skip the "Total Credit Transaction" line
			if scanner.Scan() {
				// Next line should contain the amounts
				if scanner.Scan() {
					nextLine := strings.TrimSpace(scanner.Text())
					amountRe := regexp.MustCompile(`([\d,]+\.\d{2})`)
					matches := amountRe.FindAllStringSubmatch(nextLine, -1)
					if len(matches) >= 3 {
						return parseAmount(matches[2][1]), nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("total amount credited not found")
}

func (s *BRIService) GetTotalAmountDebited(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Total Transaksi Debet`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if re.MatchString(line) {
			// Skip the "Total Debit Transaction" line
			if scanner.Scan() {
				// Next line should contain the amounts
				if scanner.Scan() {
					nextLine := strings.TrimSpace(scanner.Text())
					amountRe := regexp.MustCompile(`([\d,]+\.\d{2})`)
					matches := amountRe.FindAllStringSubmatch(nextLine, -1)
					if len(matches) >= 2 {
						return parseAmount(matches[1][1]), nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("total amount debited not found")
}

func (s *BRIService) GetClosingBalance(scanner *bufio.Scanner) (string, error) {
	re := regexp.MustCompile(`Saldo Akhir`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if re.MatchString(line) {
			// Skip the "Closing Balance" line
			if scanner.Scan() {
				// Next line should contain the amounts
				if scanner.Scan() {
					nextLine := strings.TrimSpace(scanner.Text())
					amountRe := regexp.MustCompile(`([\d,]+\.\d{2})`)
					matches := amountRe.FindAllStringSubmatch(nextLine, -1)
					if len(matches) >= 4 {
						return parseAmount(matches[3][1]), nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("closing balance not found")
}

func (s *BRIService) GetTableData(scanner *bufio.Scanner) ([]TableData, error) {
	var tableData []TableData
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Tanggal Transaksi") {
			break
		}
	}

	var currentDesc []string
	var currentDate, currentTime, currentValueDate, currentRef, currentDebit, currentCredit, currentBalance string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "Saldo Awal") {
			break
		}
		if strings.Contains(line, "Page") || strings.Contains(line, "LAPORAN TRANSAKSI FINANSIAL") {
			// skip next header
			for scanner.Scan() {
				l := strings.TrimSpace(scanner.Text())
				if strings.Contains(l, "Tanggal Transaksi") {
					break
				}
			}
		}
		fields := strings.Fields(line)
		if len(fields) >= 6 && regexp.MustCompile(`^\d{2}/\d{2}/\d{2}$`).MatchString(fields[0]) {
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
			currentTime = fields[1]
			currentValueDate = ""
			descPart := strings.Join(fields[2:len(fields)-3], " ")
			currentRef = ""
			currentDesc = []string{descPart}
			currentDebit = fields[len(fields)-3]
			currentCredit = fields[len(fields)-2]
			currentBalance = fields[len(fields)-1]
		} else if !strings.Contains(line, "Page") && !strings.Contains(line, "LAPORAN TRANSAKSI FINANSIAL") && len(fields) > 0 {
			// continue description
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

func (s *BRIService) ParseBRIStatement(inpText string) (*BRIService, error) {
	statement := NewBRIService()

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

	statement.CreditNo = ""
	statement.DebitNo = ""

	return statement, nil
}

func parseAmount(s string) string {
	return strings.TrimSpace(s)
}
