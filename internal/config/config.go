// Package config to read config.yaml.
//
// Author: selene466
// Copyright (c) 2025 selene466
// MIT License - https://mit-license.org
// Codeberg - https://codeberg.org/AutobotWS/GO-KFD-OCR
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ConfigServer `yaml:"server"`
}

type ConfigServer struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

var configData Config

func Init(dirPath string) error {
	configPath := filepath.Join(dirPath, "config.yaml")
	examplePath := filepath.Join(dirPath, "config.example.yaml")

	// 1. copy config.example.yaml if not exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		data, err := os.ReadFile(examplePath)
		if err != nil {
			return fmt.Errorf("failed to read example config: %w", err)
		}

		if err := os.WriteFile(configPath, data, 0644); err != nil {
			return fmt.Errorf("failed to create config: %w", err)
		}
	}

	// 2. read config
	configFile, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	// 3. assign to configData
	if err := yaml.Unmarshal(configFile, &configData); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return nil
}

func Server() ConfigServer {
	return configData.Server
}
