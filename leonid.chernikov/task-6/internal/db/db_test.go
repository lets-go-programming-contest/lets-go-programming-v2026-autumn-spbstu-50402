package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lets-go-programming-contest/lets-go-programming-v2026-autumn-spbstu-50402/leonid.chernikov/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errExpected = errors.New("expected error")

//nolint:gochecknoglobals // Table of test cases.
var casesGetNames = []struct {
	name       string
	mockOnFunc func(mockDB sqlmock.Sqlmock)
	expected   []string
	errorText  string
}{
	{
		name: "success",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("PIvan").
				AddRow("Lia").
				AddRow("PIvan")

			mockDB.ExpectQuery("^SELECT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  []string{"PIvan", "Lia", "PIvan"},
		errorText: "",
	},
	{
		name: "empty",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"})

			mockDB.ExpectQuery("^SELECT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  nil,
		errorText: "",
	},
	{
		name: "query error",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			mockDB.ExpectQuery("^SELECT name FROM users$").
				WillReturnError(errExpected)
		},
		expected:  nil,
		errorText: "db query",
	},
	{
		name: "scan error",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow(nil)

			mockDB.ExpectQuery("^SELECT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  nil,
		errorText: "rows scanning",
	},
	{
		name: "rows error",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("PIvan").
				RowError(0, errExpected)

			mockDB.ExpectQuery("^SELECT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  nil,
		errorText: "rows error",
	},
}

//nolint:gochecknoglobals // Table of test cases.
var casesGetUniqueNames = []struct {
	name       string
	mockOnFunc func(mockDB sqlmock.Sqlmock)
	expected   []string
	errorText  string
}{
	{
		name: "success",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("PIvan").
				AddRow("Lia")

			mockDB.ExpectQuery("^SELECT DISTINCT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  []string{"PIvan", "Lia"},
		errorText: "",
	},
	{
		name: "empty",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"})

			mockDB.ExpectQuery("^SELECT DISTINCT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  nil,
		errorText: "",
	},
	{
		name: "query error",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			mockDB.ExpectQuery("^SELECT DISTINCT name FROM users$").
				WillReturnError(errExpected)
		},
		expected:  nil,
		errorText: "db query",
	},
	{
		name: "scan error",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow(nil)

			mockDB.ExpectQuery("^SELECT DISTINCT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  nil,
		errorText: "rows scanning",
	},
	{
		name: "rows error",
		mockOnFunc: func(mockDB sqlmock.Sqlmock) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("PIvan").
				RowError(0, errExpected)

			mockDB.ExpectQuery("^SELECT DISTINCT name FROM users$").
				WillReturnRows(rows)
		},
		expected:  nil,
		errorText: "rows error",
	},
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			database, mockDB, err := sqlmock.New()
			require.NoError(t, err)

			testCase.mockOnFunc(mockDB)
			mockDB.ExpectClose()

			t.Cleanup(func() {
				require.NoError(t, database.Close())
				require.NoError(t, mockDB.ExpectationsWereMet())
			})

			service := db.New(database)

			result, err := service.GetNames()

			if testCase.errorText != "" {
				require.ErrorContains(t, err, testCase.errorText)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.expected, result)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetUniqueNames {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			database, mockDB, err := sqlmock.New()
			require.NoError(t, err)

			testCase.mockOnFunc(mockDB)
			mockDB.ExpectClose()

			t.Cleanup(func() {
				require.NoError(t, database.Close())
				require.NoError(t, mockDB.ExpectationsWereMet())
			})

			service := db.New(database)

			result, err := service.GetUniqueNames()

			if testCase.errorText != "" {
				require.ErrorContains(t, err, testCase.errorText)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.expected, result)
		})
	}
}
