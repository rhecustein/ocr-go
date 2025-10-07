// Package server
package server

import (
	"kfd-ocr/internal/config"
	monthlyBCAHandler "kfd-ocr/internal/handler/bank/monthly/bca"
	monthlyBNIHandler "kfd-ocr/internal/handler/bank/monthly/bni"
	monthlyBRIHandler "kfd-ocr/internal/handler/bank/monthly/bri"
	monthlyBTNHandler "kfd-ocr/internal/handler/bank/monthly/btn"
	monthlyCIMBHandler "kfd-ocr/internal/handler/bank/monthly/cimb"
	monthlyDKIHandler "kfd-ocr/internal/handler/bank/monthly/dki"
	monthlyMandiriHandler "kfd-ocr/internal/handler/bank/monthly/mandiri"
	"log"
	"net/http"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type GeneralResponseStruct struct {
	Status string `json:"status"`
	OCR    string `json:"ocr"`
}

func NewServer() *Server {
	config := config.Server()
	svc := &Server{
		mux:  http.NewServeMux(),
		addr: config.Host + ":" + config.Port,
	}

	// svc.mux.HandleFunc("/api/status", general.HandleStatus)
	// svc.mux.HandleFunc("/api/upload-pdf", general.HandleUploadPDF)

	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/bca", monthlyBCAHandler.HandleUploadPDFBCA)
	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/bni", monthlyBNIHandler.HandleUploadPDFBNI)
	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/bri", monthlyBRIHandler.HandleUploadPDFBRI)
	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/btn", monthlyBTNHandler.HandleUploadPDFBTN)
	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/cimb", monthlyCIMBHandler.HandleUploadPDFCIMB)
	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/dki", monthlyDKIHandler.HandleUploadPDFDKI)
	svc.mux.HandleFunc("/api/upload-pdf/bank-statement/monthly/mandiri", monthlyMandiriHandler.HandleUploadPDFMandiri)

	return svc
}

func (s *Server) Start() error {
	log.Printf("Starting server on %s", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}
