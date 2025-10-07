package main

import (
	"fmt"
	"kfd-ocr/internal/config"
	"kfd-ocr/internal/server"
	"os"
)

func main() {
	// 1. config init
	config.Init("./")

	// 1. server init
	srv := server.NewServer()

	// 2. server start
	if err := srv.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "Server error:", err)
		os.Exit(1)
	}
}
