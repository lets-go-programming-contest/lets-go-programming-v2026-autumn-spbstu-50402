package db_test

import (
	"errors"
	"testing"

	myDB "example_mock/internal/db"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

type dbTestCase struct {
	name            string
	rows            func() *sqlmock.Rows
	queryErr        error
	want            []string
	wantErr         error
	wantErrContains string
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "^SELECT name FROM users$", func(service myDB.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "^SELECT DISTINCT name FROM users$", func(service myDB.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func runDBTests(
	t *testing.T,
	query string,
	getNames func(service myDB.DBService) ([]string, error),
) {
	t.Helper()

	testNames := []string{"Alice", "Bob"}
	testCases := []dbTestCase{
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

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			expectation := mock.ExpectQuery(query)
			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(tc.rows())
			}

			mock.ExpectClose()

			service := myDB.New(mockDB)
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
