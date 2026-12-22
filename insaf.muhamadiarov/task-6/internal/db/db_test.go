package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type rowTestDb struct {
	names       []string
	errExpected error
}

var testTable = []rowTestDb{
	{
		names: []string{"Ivan", "Gena228"},
	},
	{
		names:       nil,
		errExpected: errors.New("ExpectedError"),
	},
}

func TestDBService_GetNames(t *testing.T) {
	for _, row := range testTable {
		t.Run("", func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal("sqlmock.New error: ", err)
			}

			dbService := DBService{DB: mockDB}

			mock.ExpectQuery("SELECT name FROM users").
				WillReturnRows(mockDbRows(row.names)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, names)
				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}
