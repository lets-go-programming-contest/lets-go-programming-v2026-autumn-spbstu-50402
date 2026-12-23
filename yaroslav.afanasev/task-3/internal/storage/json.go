package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Jaroslaw-super1/task-3/internal/currency"
)

const (
	dirPerm  = 0o755
	filePerm = 0o600
)

func Save(path string, rates []currency.Rate) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return fmt.Errorf("создание директории %q: %w", dir, err)
		}
	}

	data, err := json.MarshalIndent(rates, "", "  ")
	if err != nil {
		return fmt.Errorf("сериализация JSON: %w", err)
	}

	data = append(data, '\n')

	if err := os.WriteFile(path, data, filePerm); err != nil {
		return fmt.Errorf("запись файла %q: %w", path, err)
	}

	return nil
}
