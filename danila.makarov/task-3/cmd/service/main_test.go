package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPrepareCurrencies(t *testing.T) {
	rates := []CurrencyXML{
		{NumCode: 36, CharCode: "AUD", Value: "16,0102"},
		{NumCode: 826, CharCode: "GBP", Value: "43,8254"},
		{NumCode: 840, CharCode: "USD", Value: "30,9436"},
	}
	want := []Currency{
		{NumCode: 826, CharCode: "GBP", Value: 43.8254},
		{NumCode: 840, CharCode: "USD", Value: 30.9436},
		{NumCode: 36, CharCode: "AUD", Value: 16.0102},
	}

	got, err := prepareCurrencies(rates)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPrepareCurrenciesInvalidValue(t *testing.T) {
	for _, value := range []string{"", "not a number", "1,2,3"} {
		t.Run(value, func(t *testing.T) {
			if _, err := prepareCurrencies([]CurrencyXML{{Value: value}}); err == nil {
				t.Fatalf("expected an error for %q", value)
			}
		})
	}
}

func TestEmptyCurrenciesJSON(t *testing.T) {
	currencies, err := prepareCurrencies(nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(currencies)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "[]" {
		t.Fatalf("got %s, want []", data)
	}
}

func TestCurrencyJSONFields(t *testing.T) {
	data, err := json.Marshal(Currency{NumCode: 36, CharCode: "AUD", Value: 16.0102})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"num_code":36,"char_code":"AUD","value":16.0102}`
	if string(data) != want {
		t.Fatalf("got %s, want %s", data, want)
	}
}

func TestSuppliedXML(t *testing.T) {
	cases := []struct {
		file  string
		count int
		code  string
		value float64
	}{
		{file: "1.xml", count: 17, code: "UAH", value: 58.1090},
		{file: "2.xml", count: 34, code: "XDR", value: 95.7909},
		{file: "3.xml", count: 29, code: "LVL", value: 1949.1800},
		{file: "4.xml", count: 28, code: "GRD", value: 73.5600},
		{file: "5.xml", count: 18, code: "GBP", value: 51.6650},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "source", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			decoder := xml.NewDecoder(bytes.NewReader(data))
			decoder.CharsetReader = charsetReader

			var rates Rates
			if err = decoder.Decode(&rates); err != nil {
				t.Fatal(err)
			}
			currencies, err := prepareCurrencies(rates.Currencies)
			if err != nil {
				t.Fatal(err)
			}
			if len(currencies) != tc.count {
				t.Fatalf("got %d currencies, want %d", len(currencies), tc.count)
			}
			if currencies[0].CharCode != tc.code || currencies[0].Value != tc.value {
				t.Fatalf("unexpected first currency: %v", currencies[0])
			}
			for i := 1; i < len(currencies); i++ {
				if currencies[i-1].Value < currencies[i].Value {
					t.Fatal("currencies are not sorted descending")
				}
			}
		})
	}
}
