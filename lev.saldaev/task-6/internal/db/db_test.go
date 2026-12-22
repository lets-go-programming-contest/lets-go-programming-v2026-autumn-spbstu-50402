package db_test

import (
	"errors"
	"testing"

	"example_mock/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

var testNames = []string{"Alice", "Bob"}

type dbTestCase struct {
	name            string
	rows            func() *sqlmock.Rows
	queryErr        error
	want            []string
	wantErr         error
	wantErrContains string
}

var dbTestCases = []dbTestCase{
	{
		name: "success",
		rows: func() *sqlmock.Rows {
			return mockRows(testNames...)
		},
		want: testNames,
	},
	{
		name: "empty result",
		rows: func() *sqlmock.Rows {
			return sqlmock.NewRows([]string{"name"})
		},
	},
	{
		name:            "query error",
		queryErr:        errQuery,
		wantErr:         errQuery,
		wantErrContains: "db query",
	},
	{
		name: "scan error",
		rows: func() *sqlmock.Rows {
			return sqlmock.NewRows([]string{"name"}).AddRow(nil)
		},
		wantErrContains: "rows scanning",
	},
	{
		name: "rows error",
		rows: func() *sqlmock.Rows {
			return sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				RowError(0, errRows)
		},
		wantErr:         errRows,
		wantErrContains: "rows error",
	},
}

func TestGetNames(t *testing.T) {
	runDBTests(t, "^SELECT name FROM users$", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	runDBTests(t, "^SELECT DISTINCT name FROM users$", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func runDBTests(
	t *testing.T,
	query string,
	getNames func(service db.DBService) ([]string, error),
) {
	t.Helper()

	for _, tc := range dbTestCases {
		t.Run(tc.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			expectation := mock.ExpectQuery(query)
			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(tc.rows())
			}
			mock.ExpectClose()

			service := db.New(mockDB)
			got, err := getNames(service)

			if tc.wantErr != nil || tc.wantErrContains != "" {
				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}
				if tc.wantErrContains != "" {
					require.ErrorContains(t, err, tc.wantErrContains)
				}
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			}

			require.NoError(t, mockDB.Close())
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func mockRows(names ...string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}
	return rows
}
