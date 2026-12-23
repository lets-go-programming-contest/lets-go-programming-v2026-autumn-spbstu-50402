package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	ErrEmptyInputFile  = errors.New("input-file is empty")
	ErrEmptyOutputFile = errors.New("output-file is empty")
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

func Read(path string) (Config, error) {
	var cfg Config

	file, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("открытие файла %q: %w", path, err)
	}

	defer func() {
		_ = file.Close()
	}()

	if err := yaml.NewDecoder(file).Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("декодирование YAML %q: %w", path, err)
	}

	cfg.InputFile = strings.TrimSpace(cfg.InputFile)
	cfg.OutputFile = strings.TrimSpace(cfg.OutputFile)

	if cfg.InputFile == "" {
		return cfg, fmt.Errorf("%w: %s", ErrEmptyInputFile, path)
	}

	if cfg.OutputFile == "" {
		return cfg, fmt.Errorf("%w: %s", ErrEmptyOutputFile, path)
	}

	return cfg, nil
}
