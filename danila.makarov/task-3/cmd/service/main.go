package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"gopkg.in/yaml.v3"
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type CurrencyXML struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type Rates struct {
	XMLName    xml.Name      `xml:"ValCurs"`
	Currencies []CurrencyXML `xml:"Valute"`
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	if strings.EqualFold(charset, "windows-1251") {
		return charmap.Windows1251.NewDecoder().Reader(input), nil
	}

	return nil, fmt.Errorf("unsupported XML encoding: %s", charset)
}

func prepareCurrencies(rates []CurrencyXML) ([]Currency, error) {
	currencies := make([]Currency, 0, len(rates))

	for _, rate := range rates {
		value, err := strconv.ParseFloat(strings.ReplaceAll(rate.Value, ",", "."), 64)
		if err != nil {
			return nil, err
		}

		currencies = append(currencies, Currency{
			NumCode:  rate.NumCode,
			CharCode: rate.CharCode,
			Value:    value,
		})
	}

	sort.SliceStable(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})

	return currencies, nil
}

func main() {
	configPath := flag.String("config", "", "path to YAML configuration")
	flag.Parse()

	if *configPath == "" {
		panic("config flag is required")
	}

	data, err := os.ReadFile(*configPath)
	if err != nil {
		panic(err)
	}

	var config Config
	if err = yaml.Unmarshal(data, &config); err != nil {
		panic(err)
	}

	if config.InputFile == "" || config.OutputFile == "" {
		panic("input-file and output-file are required")
	}

	data, err = os.ReadFile(config.InputFile)
	if err != nil {
		panic(err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charsetReader

	var rates Rates
	if err = decoder.Decode(&rates); err != nil {
		panic(err)
	}

	for {
		token, tokenErr := decoder.Token()
		if tokenErr == io.EOF {
			break
		}
		if tokenErr != nil {
			panic(tokenErr)
		}

		switch value := token.(type) {
		case xml.Comment, xml.ProcInst:
			continue
		case xml.CharData:
			if strings.TrimSpace(string(value)) == "" {
				continue
			}
		}

		panic("unexpected data after XML root")
	}

	currencies, err := prepareCurrencies(rates.Currencies)
	if err != nil {
		panic(err)
	}

	data, err = json.MarshalIndent(currencies, "", "    ")
	if err != nil {
		panic(err)
	}

	if err = os.MkdirAll(filepath.Dir(config.OutputFile), 0755); err != nil {
		panic(err)
	}

	if err = os.WriteFile(config.OutputFile, data, 0644); err != nil {
		panic(err)
	}
}
