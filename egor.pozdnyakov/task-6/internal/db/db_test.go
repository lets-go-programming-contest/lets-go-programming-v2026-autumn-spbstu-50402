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
	name     string
	rows     *sqlmock.Rows
	queryErr error
	expected []string
	errText  string
}

func newRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"name"})
}

func newTestCases() []testCase {
	return []testCase{
		{
			name:     "several names",
			rows:     newRows().AddRow("Ivan").AddRow("Anna"),
			expected: []string{"Ivan", "Anna"},
		},
		{
			name: "no names",
			rows: newRows(),
		},
		{
			name:     "query error",
			rows:     newRows(),
			queryErr: errDatabase,
			errText:  "db query: database failure",
		},
		{
			name:    "scan error",
			rows:    newRows().AddRow(nil),
			errText: "rows scanning",
		},
		{
			name:    "rows error",
			rows:    newRows().AddRow("Ivan").AddRow("Anna").RowError(1, errDatabase),
			errText: "rows error: database failure",
		},
	}
}

func newService(t *testing.T, query string, test testCase) db.DBService {
	t.Helper()

	mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	mock.ExpectQuery(query).WillReturnRows(test.rows).WillReturnError(test.queryErr)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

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

	for _, test := range newTestCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			names, err := newService(t, namesQuery, test).GetNames()
			requireResult(t, test, names, err)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, test := range newTestCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			names, err := newService(t, uniqueNamesQuery, test).GetUniqueNames()
			requireResult(t, test, names, err)
		})
	}
}
