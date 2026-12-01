package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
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

const (
	directoryPermissions = 0o755
	filePermissions      = 0o600
)

var (
	errUnsupportedEncoding = errors.New("unsupported XML encoding")
	errUnexpectedXMLData   = errors.New("unexpected data after XML root")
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

	return nil, fmt.Errorf("%w: %s", errUnsupportedEncoding, charset)
}

func checkXMLTail(decoder *xml.Decoder) error {
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("read XML tail: %w", err)
		}

		switch value := token.(type) {
		case xml.Comment, xml.ProcInst:
			continue
		case xml.CharData:
			if strings.TrimSpace(string(value)) == "" {
				continue
			}
		}

		return errUnexpectedXMLData
	}
}

func prepareCurrencies(rates []CurrencyXML) ([]Currency, error) {
	currencies := make([]Currency, 0, len(rates))

	for _, rate := range rates {
		value, err := strconv.ParseFloat(strings.ReplaceAll(rate.Value, ",", "."), 64)
		if err != nil {
			return nil, fmt.Errorf("parse currency value %q: %w", rate.Value, err)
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

	if err = checkXMLTail(decoder); err != nil {
		panic(err)
	}

	currencies, err := prepareCurrencies(rates.Currencies)
	if err != nil {
		panic(err)
	}

	data, err = json.MarshalIndent(currencies, "", "    ")
	if err != nil {
		panic(err)
	}

	if err = os.MkdirAll(filepath.Dir(config.OutputFile), directoryPermissions); err != nil {
		panic(err)
	}

	if err = os.WriteFile(config.OutputFile, data, filePermissions); err != nil {
		panic(err)
	}
}
