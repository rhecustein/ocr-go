// Package monthly for Mandiri Handler.
//
// Author: selene466
// Copyright (c) 2025 selene466
// MIT License - https://mit-license.org
// Codeberg - https://codeberg.org/AutobotWS/GO-KFD-OCR
package monthly

import (
	"encoding/json"
	"fmt"
	"io"
	"kfd-ocr/internal/gs"
	monthly "kfd-ocr/internal/services/ocr/bank/monthly/mandiri"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type GeneralResponseStruct struct {
	Status string                 `json:"status"`
	OCR    monthly.MandiriService `json:"ocr"`
}

func HandleUploadPDFMandiri(w http.ResponseWriter, r *http.Request) {
	mandiriService := monthly.NewMandiriService()
	log.Println("New Request: Bank monthly Mandiri")
	response := GeneralResponseStruct{
		Status: "OK",
	}

	w.Header().Set("Content-Type", "application/json")

	// 1. check method
	if r.Method != http.MethodPost {
		response.Status = "Invalid method"
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response)
		return
	}

	// 2. form size limit 20 MB
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		response.Status = "Bad Request"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// 3. check file
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Status = "No File"
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}
	defer file.Close()

	// 4. save file
	fileName, fileExt := parseFilename(header.Filename)
	fileString := "/tmp/kfdocr-" + fileName + "-" + strconv.FormatInt(time.Now().Unix(), 10)
	filePath := fileString + fileExt
	dst, err := os.Create(filePath)
	if err != nil {
		response.Status = "Could not create file"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		response.Status = "Failed to save file"
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// 6. delete file
	defer func() {
		matches, err := filepath.Glob(fileString + "*")
		if err != nil {
			log.Printf("Failed to glob files: %v", err)
			return
		}
		for _, match := range matches {
			if err := os.RemoveAll(match); err != nil {
				log.Printf("Failed to remove file %s: %v", match, err)
			}
		}
	}()

	// 5. process file
	processedText := gs.ConvertTEXT(filePath)
	processedResult, err := mandiriService.ParseMandiriStatement(processedText)
	if err != nil {
		response.Status = fmt.Sprintf("%s", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}
	response.OCR.PeriodFrom = processedResult.PeriodFrom
	response.OCR.PeriodTo = processedResult.PeriodTo
	response.OCR.AccountNo = processedResult.AccountNo
	response.OCR.Currency = processedResult.Currency
	response.OCR.Branch = processedResult.Branch
	response.OCR.OpeningBalance = processedResult.OpeningBalance
	response.OCR.CreditNo = processedResult.CreditNo
	response.OCR.DebitNo = processedResult.DebitNo
	response.OCR.TotalAmountCredited = processedResult.TotalAmountCredited
	response.OCR.TotalAmountDebited = processedResult.TotalAmountDebited
	response.OCR.ClosingBalance = processedResult.ClosingBalance
	response.OCR.TableData = processedResult.TableData

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode bank monthly Mandiri response: %v", err)
	}
	log.Println("Done Request: bank monthly Mandiri")
}

func parseFilename(filename string) (string, string) {
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	sanitizedName := strings.ReplaceAll(name, " ", "_")
	sanitizedName = regexp.MustCompile(`[^a-zA-Z0-9_-]`).ReplaceAllString(sanitizedName, "")
	return sanitizedName, ext
}
