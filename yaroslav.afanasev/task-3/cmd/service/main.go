package main

import (
	"flag"
	"fmt"

	"github.com/Jaroslaw-super1/task-3/internal/cbr"
	"github.com/Jaroslaw-super1/task-3/internal/config"
	"github.com/Jaroslaw-super1/task-3/internal/storage"
)

func main() {
	configPath := flag.String("config", "", "путь к YAML-файлу конфигурации")
	flag.Parse()

	if *configPath == "" {
		panic("не задан обязательный флаг -config")
	}

	cfg, err := config.Read(*configPath)
	if err != nil {
		panic(fmt.Errorf("ошибка чтения конфигурации: %w", err))
	}

	rates, err := cbr.Parse(cfg.InputFile)
	if err != nil {
		panic(fmt.Errorf("ошибка обработки XML: %w", err))
	}

	if err := storage.Save(cfg.OutputFile, rates); err != nil {
		panic(fmt.Errorf("ошибка сохранения JSON: %w", err))
	}
}
