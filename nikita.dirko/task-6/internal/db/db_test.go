package db_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/Alastor20/task-6/internal/db"
)

var (
	errUnsupportedProtocol = errors.New("protocol not implemented")
	errRowsIterationFailed = errors.New("rows iteration failed")
)

type testDB struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func newTestDB(t *testing.T) testDB {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sql mock: %v", err)
	}

	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	return testDB{service: db.New(sqlDB), mock: mock}
}

func TestGetNames_Success(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"}).AddRow("Levi").AddRow("Pravi")
	td.mock.ExpectQuery(`SELECT .* FROM users`).WillReturnRows(rows)

	got, err := td.service.GetNames()
	if err != nil {
		t.Fatalf("GetNames returned unexpected error: %v", err)
	}

	want := []string{"Levi", "Pravi"}
	if len(got) != len(want) {
		t.Fatalf("len(got)=%d, want=%d (got=%v)", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetUniqueNames_Success(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"}).AddRow("Levi").AddRow("Pravi")
	td.mock.ExpectQuery(`SELECT DISTINCT .* FROM users`).WillReturnRows(rows)

	got, err := td.service.GetUniqueNames()
	if err != nil {
		t.Fatalf("GetUniqueNames returned unexpected error: %v", err)
	}

	want := []string{"Levi", "Pravi"}
	if len(got) != len(want) {
		t.Fatalf("len(got)=%d, want=%d (got=%v)", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetNames_EmptyResult(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"})
	td.mock.ExpectQuery(`SELECT .* FROM users`).WillReturnRows(rows)

	got, err := td.service.GetNames()
	if err != nil {
		t.Fatalf("GetNames returned unexpected error: %v", err)
	}

	if len(got) != 0 {
		t.Fatalf("expected empty result, got %v", got)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetNames_QueryError(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	td.mock.ExpectQuery(`SELECT .* FROM users`).WillReturnError(errUnsupportedProtocol)

	_, err := td.service.GetNames()
	if err == nil {
		t.Fatal("expected error from GetNames, got nil")
	}

	if err.Error() != "db query: "+errUnsupportedProtocol.Error() {
		t.Fatalf("unexpected wrapped error: %v", err)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetNames_ScanError(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
	td.mock.ExpectQuery(`SELECT .* FROM users`).WillReturnRows(rows)

	_, err := td.service.GetNames()
	if err == nil {
		t.Fatal("expected scan error from GetNames, got nil")
	}

	if !strings.HasPrefix(err.Error(), "rows scanning: ") {
		t.Fatalf("unexpected wrapped error: %v", err)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetNames_RowsError(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"}).AddRow("Levi").RowError(0, errRowsIterationFailed)
	td.mock.ExpectQuery(`SELECT .* FROM users`).WillReturnRows(rows)

	_, err := td.service.GetNames()
	if err == nil {
		t.Fatal("expected rows error from GetNames, got nil")
	}

	if !errors.Is(err, errRowsIterationFailed) {
		t.Fatalf("expected wrapped error to be %v, got %v", errRowsIterationFailed, err)
	}

	if err.Error() != "rows error: "+errRowsIterationFailed.Error() {
		t.Fatalf("unexpected wrapped error: %v", err)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetUniqueNames_QueryError(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	td.mock.ExpectQuery(`SELECT DISTINCT .* FROM users`).WillReturnError(errUnsupportedProtocol)

	_, err := td.service.GetUniqueNames()
	if err == nil {
		t.Fatal("expected error from GetUniqueNames, got nil")
	}

	if err.Error() != "db query: "+errUnsupportedProtocol.Error() {
		t.Fatalf("unexpected wrapped error: %v", err)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetUniqueNames_ScanError(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
	td.mock.ExpectQuery(`SELECT DISTINCT .* FROM users`).WillReturnRows(rows)

	_, err := td.service.GetUniqueNames()
	if err == nil {
		t.Fatal("expected scan error from GetUniqueNames, got nil")
	}

	if !strings.HasPrefix(err.Error(), "rows scanning: ") {
		t.Fatalf("unexpected wrapped error: %v", err)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetUniqueNames_RowsError(t *testing.T) {
	t.Parallel()

	td := newTestDB(t)

	rows := sqlmock.NewRows([]string{"name"}).AddRow("Levi").RowError(0, errRowsIterationFailed)
	td.mock.ExpectQuery(`SELECT DISTINCT .* FROM users`).WillReturnRows(rows)

	_, err := td.service.GetUniqueNames()
	if err == nil {
		t.Fatal("expected rows error from GetUniqueNames, got nil")
	}

	if !errors.Is(err, errRowsIterationFailed) {
		t.Fatalf("expected wrapped error to be %v, got %v", errRowsIterationFailed, err)
	}

	if err.Error() != "rows error: "+errRowsIterationFailed.Error() {
		t.Fatalf("unexpected wrapped error: %v", err)
	}

	if err := td.mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
