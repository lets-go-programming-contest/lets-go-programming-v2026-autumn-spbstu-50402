package cbr

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Jaroslaw-super1/task-3/internal/currency"
	"golang.org/x/net/html/charset"
)

var ErrNoValutes = errors.New("no valutes found in XML")

func Parse(path string) ([]currency.Rate, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("открытие XML %q: %w", path, err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var doc currency.ValCurs
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("декодирование XML %q: %w", path, err)
	}

	if len(doc.Valutes) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoValutes, path)
	}

	rates := make([]currency.Rate, 0, len(doc.Valutes))

	for _, entry := range doc.Valutes {
		if strings.TrimSpace(entry.NumCode) == "" &&
			strings.TrimSpace(entry.CharCode) == "" &&
			strings.TrimSpace(entry.Value) == "" {
			continue
		}

		rate, err := currency.NewRate(entry.NumCode, entry.CharCode, entry.Value)
		if err != nil {
			return nil, fmt.Errorf("валюта %q: %w", entry.CharCode, err)
		}

		rates = append(rates, rate)
	}

	currency.SortDescending(rates)

	return rates, nil
}
