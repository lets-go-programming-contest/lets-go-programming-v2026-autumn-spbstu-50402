package currency

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Rate struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type ValCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

func NewRate(numCodeRaw, charCodeRaw, valueRaw string) (Rate, error) {
	numCode, err := strconv.Atoi(strings.TrimSpace(numCodeRaw))
	if err != nil {
		return Rate{}, fmt.Errorf("некорректный NumCode %q: %w", numCodeRaw, err)
	}

	normalized := strings.ReplaceAll(strings.TrimSpace(valueRaw), ",", ".")

	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return Rate{}, fmt.Errorf("некорректное Value %q: %w", valueRaw, err)
	}

	return Rate{
		NumCode:  numCode,
		CharCode: strings.TrimSpace(charCodeRaw),
		Value:    value,
	}, nil
}

func SortDescending(rates []Rate) {
	slices.SortFunc(rates, func(a, b Rate) int {
		return cmp.Compare(b.Value, a.Value)
	})
}
