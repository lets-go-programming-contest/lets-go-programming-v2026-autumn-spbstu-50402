package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type config struct {
	Input  string `yaml:"input-file"`
	Output string `yaml:"output-file"`
}

func convert(path string) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("decode config: %w", err)
	}

	return nil
}

func main() {
	path := flag.String("config", "", "path to YAML config")
	flag.Parse()

	if err := convert(*path); err != nil {
		panic(err)
	}
}
