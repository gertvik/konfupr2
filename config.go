package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	PackageName        string `toml:"package_name"`
	RepositoryURL      string `toml:"repository_url"`
	TestRepositoryMode string `toml:"test_repository_mode"`
	PackageVersion     string `toml:"package_version"`
	ASCIITreeOutput    bool   `toml:"ascii_tree_output"`
	FilterSubstring    string `toml:"filter_substring"`
}

func (c *Config) Validate() []error {
	var errors []error

	if strings.TrimSpace(c.PackageName) == "" {
		errors = append(errors, fmt.Errorf("package_name: не может быть пустым"))
	}

	if strings.TrimSpace(c.RepositoryURL) == "" {
		errors = append(errors, fmt.Errorf("repository_url: не может быть пустым"))
	}

	validModes := map[string]bool{
		"local":  true,
		"remote": true,
		"file":   true,
	}
	if !validModes[strings.ToLower(c.TestRepositoryMode)] {
		errors = append(errors, fmt.Errorf("test_repository_mode: должен быть одним из: local, remote, file (получено: %s)", c.TestRepositoryMode))
	}

	if strings.TrimSpace(c.PackageVersion) == "" {
		errors = append(errors, fmt.Errorf("package_version: не может быть пустым"))
	}

	return errors
}

func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла конфигурации: %w", err)
	}

	var config Config
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("ошибка парсинга TOML: %w", err)
	}

	if validationErrors := config.Validate(); len(validationErrors) > 0 {
		var errorMessages []string
		for _, err := range validationErrors {
			errorMessages = append(errorMessages, err.Error())
		}
		return nil, fmt.Errorf("ошибки валидации конфигурации:\n  - %s", strings.Join(errorMessages, "\n  - "))
	}

	return &config, nil
}

func (c *Config) PrintConfig() {
	fmt.Println("=== Параметры конфигурации ===")
	fmt.Printf("package_name: %s\n", c.PackageName)
	fmt.Printf("repository_url: %s\n", c.RepositoryURL)
	fmt.Printf("test_repository_mode: %s\n", c.TestRepositoryMode)
	fmt.Printf("package_version: %s\n", c.PackageVersion)
	fmt.Printf("ascii_tree_output: %v\n", c.ASCIITreeOutput)
	fmt.Printf("filter_substring: %s\n", c.FilterSubstring)
	fmt.Println("==============================")
}
