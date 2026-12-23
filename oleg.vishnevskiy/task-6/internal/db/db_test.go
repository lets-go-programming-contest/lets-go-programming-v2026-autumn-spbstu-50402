package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/voleg904/task-6/internal/db"
)

const (
	query       = "SELECT name FROM users"
	uniqueQuery = "SELECT DISTINCT name FROM users"
)

var (
	errQuery            = errors.New("query error")
	errIterationFailure = errors.New("iteration failed")
)

type dbTestCase struct {
	name     string
	rows     *sqlmock.Rows
	queryErr error
	need     []string
	needErr  string
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	cases := []dbTestCase{
		{
			name: "multiple rows",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name1").
				AddRow("name2"),
			need: []string{"name1", "name2"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			need: nil,
		},
		{
			name:     "query error",
			queryErr: errQuery,
			need:     nil,
			needErr:  "db query: query error",
		},
		{
			name:    "scan error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			need:    nil,
			needErr: "rows scanning:",
		},
		{
			name: "rows.Err error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name1").
				AddRow("name2").
				RowError(1, errIterationFailure),
			need:    nil,
			needErr: "rows error: iteration failed",
		},
	}

	runDBTests(t, query, cases, func(svc db.DBService) ([]string, error) {
		return svc.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	cases := []dbTestCase{
		{
			name: "success with multiple rows",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name1").
				AddRow("name2").
				AddRow("name3"),
			need: []string{"name1", "name2", "name3"},
		},
		{
			name: "success with empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			need: nil,
		},
		{
			name:     "query error",
			queryErr: errQuery,
			need:     nil,
			needErr:  "db query: query error",
		},
		{
			name:    "scan error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			need:    nil,
			needErr: "rows scanning:",
		},
		{
			name: "row error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name1").
				AddRow("name2").
				RowError(1, errIterationFailure),
			need:    nil,
			needErr: "rows error: iteration failed",
		},
	}

	runDBTests(t, uniqueQuery, cases, func(svc db.DBService) ([]string, error) {
		return svc.GetUniqueNames()
	})
}

func runDBTests(
	t *testing.T,
	query string,
	cases []dbTestCase,
	method func(db.DBService) ([]string, error),
) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer sqlDB.Close()

			if tc.queryErr != nil {
				mock.ExpectQuery(query).WillReturnError(tc.queryErr)
			} else {
				mock.ExpectQuery(query).WillReturnRows(tc.rows)
			}

			svc := db.New(sqlDB)
			got, err := method(svc)

			if tc.needErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.needErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tc.need, got)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
