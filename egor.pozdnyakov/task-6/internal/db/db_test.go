package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/R0me0Star/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

var errDatabase = errors.New("database failure")

type testCase struct {
	name       string
	mockOnFunc func(mock sqlmock.Sqlmock, query string)
	expected   []string
	errText    string
}

//nolint:gochecknoglobals
var casesNames = []testCase{
	{
		name: "several names",
		mockOnFunc: func(mock sqlmock.Sqlmock, query string) {
			rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Anna")
			mock.ExpectQuery(query).WillReturnRows(rows)
		},
		expected: []string{"Ivan", "Anna"},
		errText:  "",
	},
	{
		name: "no names",
		mockOnFunc: func(mock sqlmock.Sqlmock, query string) {
			rows := sqlmock.NewRows([]string{"name"})
			mock.ExpectQuery(query).WillReturnRows(rows)
		},
		expected: nil,
		errText:  "",
	},
	{
		name: "query error",
		mockOnFunc: func(mock sqlmock.Sqlmock, query string) {
			mock.ExpectQuery(query).WillReturnError(errDatabase)
		},
		expected: nil,
		errText:  "db query: database failure",
	},
	{
		name: "scan error",
		mockOnFunc: func(mock sqlmock.Sqlmock, query string) {
			rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
			mock.ExpectQuery(query).WillReturnRows(rows)
		},
		expected: nil,
		errText:  "rows scanning",
	},
	{
		name: "rows error",
		mockOnFunc: func(mock sqlmock.Sqlmock, query string) {
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("Ivan").
				AddRow("Anna").
				RowError(1, errDatabase)
			mock.ExpectQuery(query).WillReturnRows(rows)
		},
		expected: nil,
		errText:  "rows error: database failure",
	},
}

func newService(t *testing.T, query string, test testCase) db.DBService {
	t.Helper()

	mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	test.mockOnFunc(mock, query)

	return db.New(mockDB)
}

func requireResult(t *testing.T, test testCase, actual []string, err error) {
	t.Helper()

	if test.errText != "" {
		require.ErrorContains(t, err, test.errText)
		require.Nil(t, actual)

		return
	}

	require.NoError(t, err)
	require.Equal(t, test.expected, actual)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, test := range casesNames {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			names, err := newService(t, namesQuery, test).GetNames()
			requireResult(t, test, names, err)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, test := range casesNames {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			names, err := newService(t, uniqueNamesQuery, test).GetUniqueNames()
			requireResult(t, test, names, err)
		})
	}
}
