package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Alastor20/task-6/internal/db"
)

var (
	errUnsupportedProtocol = errors.New("protocol not implemented")
	errRowsIterationFailed = errors.New("rows iteration failed")
)

type getNamesTestCase struct {
	name            string
	setupMock       func(sqlmock.Sqlmock)
	want            []string
	wantErr         error
	wantErrContains string
}

type testDB struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func newTestDB(t *testing.T) testDB {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, sqlDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return testDB{db.New(sqlDB), mock}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	helperGetNamesTests(t, `SELECT .* FROM users`, func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	helperGetNamesTests(t, `SELECT DISTINCT .* FROM users`, func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func helperGetNamesTests(
	t *testing.T,
	queryPattern string,
	getNames func(db.DBService) ([]string, error),
) {
	t.Helper()

	tests := []getNamesTestCase{
		{
			name: "multiple names",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(queryPattern).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Levi").AddRow("Pravi"),
				)
			},
			want: []string{"Levi", "Pravi"},
		},
		{
			name: "single name",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(queryPattern).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Levi"),
				)
			},
			want: []string{"Levi"},
		},
		{
			name: "empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(queryPattern).WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(queryPattern).WillReturnError(errUnsupportedProtocol)
			},
			wantErr:         errUnsupportedProtocol,
			wantErrContains: "db query: ",
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(queryPattern).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow(nil),
				)
			},
			wantErrContains: "rows scanning: ",
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(queryPattern).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Levi").RowError(0, errRowsIterationFailed),
				)
			},
			wantErr:         errRowsIterationFailed,
			wantErrContains: "rows error: ",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			td := newTestDB(t)
			test.setupMock(td.mock)

			got, err := getNames(td.service)

			if test.wantErr != nil || test.wantErrContains != "" {
				require.Error(t, err)

				if test.wantErr != nil {
					require.ErrorIs(t, err, test.wantErr)
				}

				if test.wantErrContains != "" {
					require.ErrorContains(t, err, test.wantErrContains)
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, test.want, got)
			}

			require.NoError(t, td.mock.ExpectationsWereMet())
		})
	}
}
