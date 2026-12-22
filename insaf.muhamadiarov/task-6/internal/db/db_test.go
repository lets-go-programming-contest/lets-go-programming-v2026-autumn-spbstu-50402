package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/InsafM1/task-6/internal/db"
)

//nolint:gochecknoglobals // static errors for tests
var (
	errQuery = errors.New("query error")
	errRows  = errors.New("rows error")
)

//nolint:gochecknoglobals // test cases table
var testTable = []rowTestDB{
	{
		names: []string{"Ivan", "Gena228"},
	},
	{
		errExpected: errQuery,
	},
	{
		extraColumns: true,
	},
	{
		names:    []string{"x"},
		rowError: errRows,
	},
}

type rowTestDB struct {
	names        []string
	errExpected  error
	extraColumns bool
	rowError     error
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	for _, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal("sqlmock.New error: ", err)
			}

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT name FROM users").
				WillReturnRows(mockDBRows(row)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, names)

				return
			}

			if row.extraColumns || row.rowError != nil {
				require.Error(t, err)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal("sqlmock.New error: ", err)
			}

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT DISTINCT name FROM users").
				WillReturnRows(mockDBRows(row)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetUniqueNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, names)

				return
			}

			if row.extraColumns || row.rowError != nil {
				require.Error(t, err)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}

func mockDBRows(row rowTestDB) *sqlmock.Rows {
	if row.extraColumns {
		rows := sqlmock.NewRows([]string{"name", "extra"})
		rows.AddRow("x", "y")

		return rows
	}

	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range row.names {
		rows = rows.AddRow(name)
	}

	if row.rowError != nil {
		rows.RowError(0, row.rowError)
	}

	return rows
}
