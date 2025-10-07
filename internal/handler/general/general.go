package general

import (
	"encoding/json"
	"io"
	"kfd-ocr/internal/gs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type GeneralResponseStruct struct {
	Status string `json:"status"`
	OCR    string `json:"ocr"`
}

func HandleStatus(w http.ResponseWriter, r *http.Request) {
	log.Println("New Request: status")
	response := GeneralResponseStruct{
		Status: "OK",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode status response: %v", err)
	}
	log.Println("Done Request: status")
}

func HandleUploadPDF(w http.ResponseWriter, r *http.Request) {
	log.Println("New Request: upload-pdf")
	response := GeneralResponseStruct{
		Status: "OK",
	}

	w.Header().Set("Content-Type", "application/json")

	// 1. Check method
	if r.Method != http.MethodPost {
		response.Status = "Invalid method"
		json.NewEncoder(w).Encode(response)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// 2. Form size limit 10 MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Status = "Bad Request"
		json.NewEncoder(w).Encode(response)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// 3. Check file
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Status = "No File"
		json.NewEncoder(w).Encode(response)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 4. Save file
	fileName, fileExt := parseFilename(header.Filename)
	fileString := "/tmp/kfdocr-" + fileName + "-" + strconv.FormatInt(time.Now().Unix(), 10)
	filePath := fileString + fileExt
	dst, err := os.Create(filePath)
	if err != nil {
		response.Status = "Could not create file"
		json.NewEncoder(w).Encode(response)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		response.Status = "Failed to save file"
		json.NewEncoder(w).Encode(response)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// 5. Process file
	_ = gs.ConvertTEXT(filePath)
	// response.OCR.Invoice.Judul = ""
	// if result, err := s.briService.GetTitle(processedText); err == nil {
	// 	response.OCR.Invoice.Judul = result
	// }

	// 6. Delete file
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

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode upload-pdf response: %v", err)
	}
	log.Println("Done Request: upload-pdf")
}

func parseFilename(filename string) (name string, ext string) {
	ext = filepath.Ext(filename)
	name = strings.TrimSuffix(filename, ext)
	return
}
