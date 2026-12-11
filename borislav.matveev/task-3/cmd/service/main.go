package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
	"gopkg.in/yaml.v3"
)

type config struct {
	Input  string `yaml:"input-file"`
	Output string `yaml:"output-file"`
}

type currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

const (
	dirMode  = 0o750
	fileMode = 0o600
)

func readCurrencies(path string) ([]currency, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read rates: %w", err)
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
		return nil, fmt.Errorf("decode rates: %w", err)
	}

	result := make([]currency, 0, len(rates.Entries))

	for _, entry := range rates.Entries {
		value, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(entry.Value), ",", ".", 1), 64)
		if err != nil {
			return nil, fmt.Errorf("parse value for %s: %w", entry.CharCode, err)
		}

		result = append(result, currency{NumCode: entry.NumCode, CharCode: entry.CharCode, Value: value})
	}

	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	return result, nil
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

	rates, err := readCurrencies(cfg.Input)
	if err != nil {
		return err
	}

	output, err := json.MarshalIndent(rates, "", "  ")
	if err != nil {
		return fmt.Errorf("encode rates: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.Output), dirMode); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(cfg.Output, output, fileMode); err != nil {
		return fmt.Errorf("write output: %w", err)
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
