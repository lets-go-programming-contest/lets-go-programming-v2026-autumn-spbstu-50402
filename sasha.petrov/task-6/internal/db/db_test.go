package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Sp0146001/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	allNamesQuery    = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

var (
	errDatabaseUnavailable = errors.New("database unavailable")
	errRowFailure          = errors.New("row failure")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	queryError := errDatabaseUnavailable
	scanErrorRows := sqlmock.NewRows([]string{"name", "extra"}).AddRow("Alice", "extra")
	iterationErrorRows := sqlmock.NewRows([]string{"name"}).AddRow("Alice")
	iterationErrorRows.RowError(0, errRowFailure)

	testCases := []struct {
		name          string
		rows          *sqlmock.Rows
		queryError    error
		wantNames     []string
		wantError     error
		wantErrorText string
	}{
		{
			name:      "returns all names",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"),
			wantNames: []string{"Alice", "Bob"},
		},
		{
			name:          "query fails",
			queryError:    queryError,
			wantError:     queryError,
			wantErrorText: "db query",
		},
		{
			name:          "scanning fails",
			rows:          scanErrorRows,
			wantErrorText: "rows scanning",
		},
		{
			name:          "row iteration fails",
			rows:          iterationErrorRows,
			wantErrorText: "rows error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			cleanupMockDatabase(t, sqlDB, mock)

			if testCase.queryError != nil {
				mock.ExpectQuery(allNamesQuery).WillReturnError(testCase.queryError)
			} else {
				mock.ExpectQuery(allNamesQuery).WillReturnRows(testCase.rows)
			}

			mock.ExpectClose()

			names, err := db.New(sqlDB).GetNames()

			if testCase.wantErrorText != "" {
				require.ErrorContains(t, err, testCase.wantErrorText)
				require.Equal(t, testCase.wantNames, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.wantNames, names)
			}

			if testCase.wantError != nil {
				require.ErrorIs(t, err, testCase.wantError)
			}
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	queryError := errDatabaseUnavailable
	badRows := sqlmock.NewRows([]string{"name", "extra"}).AddRow("Alice", "extra")
	rowErrorRows := sqlmock.NewRows([]string{"name"}).AddRow("Alice")
	rowErrorRows.RowError(0, errRowFailure)

	testCases := []struct {
		name          string
		rows          *sqlmock.Rows
		queryError    error
		wantNames     []string
		wantError     error
		wantErrorText string
	}{
		{
			name:      "returns unique names",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"),
			wantNames: []string{"Alice", "Bob"},
		},
		{
			name:          "query fails",
			queryError:    queryError,
			wantError:     queryError,
			wantErrorText: "db query",
		},
		{
			name:          "scanning fails",
			rows:          badRows,
			wantErrorText: "rows scanning",
		},
		{
			name:          "row iteration fails",
			rows:          rowErrorRows,
			wantErrorText: "rows error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			cleanupMockDatabase(t, sqlDB, mock)

			if testCase.queryError != nil {
				mock.ExpectQuery(uniqueNamesQuery).WillReturnError(testCase.queryError)
			} else {
				mock.ExpectQuery(uniqueNamesQuery).WillReturnRows(testCase.rows)
			}

			mock.ExpectClose()

			names, err := db.New(sqlDB).GetUniqueNames()

			if testCase.wantErrorText != "" {
				require.ErrorContains(t, err, testCase.wantErrorText)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, testCase.wantNames, names)

			if testCase.wantError != nil {
				require.ErrorIs(t, err, testCase.wantError)
			}
		})
	}
}

func cleanupMockDatabase(t *testing.T, sqlDB *sql.DB, mock sqlmock.Sqlmock) {
	t.Helper()

	t.Cleanup(func() {
		require.NoError(t, sqlDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
