package main

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/net/html/charset"
	"gopkg.in/yaml.v3"
)

type config struct {
	Input  string `yaml:"input-file"`
	Output string `yaml:"output-file"`
}

func readCurrencies(path string) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("read rates: %w", err)
	}

	var rates struct {
		XMLName xml.Name `xml:"ValCurs"`
		Entries []struct {
			NumCode  int    `xml:"NumCode"`
			CharCode string `xml:"CharCode"`
			Value    string `xml:"Value"`
		} `xml:"Valute"`
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	if err := decoder.Decode(&rates); err != nil {
		return fmt.Errorf("decode rates: %w", err)
	}

	return nil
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

	return readCurrencies(cfg.Input)
}

func main() {
	path := flag.String("config", "", "path to YAML config")
	flag.Parse()

	if err := convert(*path); err != nil {
		panic(err)
	}
}
