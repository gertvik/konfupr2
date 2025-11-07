package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// Определение флага командной строки для пути к конфигурационному файлу
	configPath := flag.String("config", "config.toml", "Путь к конфигурационному файлу TOML")
	flag.Parse()

	// Загрузка конфигурации
	config, err := LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка загрузки конфигурации: %v\n", err)
		os.Exit(1)
	}

	// Вывод всех параметров конфигурации
	config.PrintConfig()
}

