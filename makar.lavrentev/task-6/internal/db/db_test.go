package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Pilipchenok/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	nameColumn          = "name"
	queryGetNames       = "^SELECT name FROM users$"
	queryGetUniqueNames = "^SELECT DISTINCT name FROM users$"
	expectedScanErr     = "rows scanning"
)

type dbTestCase struct {
	name            string
	setupMock       func(t *testing.T, mock sqlmock.Sqlmock)
	expectedNames   []string
	expectedErr     error
	expectedErrText string
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)
	require.Equal(t, mockDB, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			testCase.setupMock(t, mock)

			service := db.New(mockDB)
			names, err := service.GetNames()

			helperRequireNamesResult(t, names, err, testCase)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetUniqueNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			testCase.setupMock(t, mock)

			service := db.New(mockDB)
			names, err := service.GetUniqueNames()

			helperRequireNamesResult(t, names, err, testCase)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func expectedUsers() []string {
	return []string{"Alice", "Bob"}
}

func casesGetNames() []dbTestCase {
	return []dbTestCase{
		{
			name: "returns names",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				mock.ExpectQuery(queryGetNames).WillReturnRows(mockNameRows(expectedUsers()))
			},
			expectedNames:   expectedUsers(),
			expectedErr:     nil,
			expectedErrText: "",
		},
		{
			name: "returns empty result",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				mock.ExpectQuery(queryGetNames).WillReturnRows(mockNameRows(nil))
			},
			expectedNames:   nil,
			expectedErr:     nil,
			expectedErrText: "",
		},
		{
			name: "query error",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				mock.ExpectQuery(queryGetNames).WillReturnError(sql.ErrConnDone)
			},
			expectedNames:   nil,
			expectedErr:     sql.ErrConnDone,
			expectedErrText: "",
		},
		{
			name: "scan error",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery(queryGetNames).WillReturnRows(rows)
			},
			expectedNames:   nil,
			expectedErr:     nil,
			expectedErrText: expectedScanErr,
		},
		{
			name: "rows error",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				rows := mockNameRows(expectedUsers()).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(queryGetNames).WillReturnRows(rows)
			},
			expectedNames:   nil,
			expectedErr:     sql.ErrTxDone,
			expectedErrText: "",
		},
	}
}

func casesGetUniqueNames() []dbTestCase {
	return []dbTestCase{
		{
			name: "returns unique names",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				mock.ExpectQuery(queryGetUniqueNames).WillReturnRows(mockNameRows(expectedUsers()))
			},
			expectedNames:   expectedUsers(),
			expectedErr:     nil,
			expectedErrText: "",
		},
		{
			name: "returns empty result",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				mock.ExpectQuery(queryGetUniqueNames).WillReturnRows(mockNameRows(nil))
			},
			expectedNames:   nil,
			expectedErr:     nil,
			expectedErrText: "",
		},
		{
			name: "query error",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				mock.ExpectQuery(queryGetUniqueNames).WillReturnError(sql.ErrConnDone)
			},
			expectedNames:   nil,
			expectedErr:     sql.ErrConnDone,
			expectedErrText: "",
		},
		{
			name: "scan error",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery(queryGetUniqueNames).WillReturnRows(rows)
			},
			expectedNames:   nil,
			expectedErr:     nil,
			expectedErrText: expectedScanErr,
		},
		{
			name: "rows error",
			setupMock: func(t *testing.T, mock sqlmock.Sqlmock) {
				t.Helper()

				rows := mockNameRows(expectedUsers()).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(queryGetUniqueNames).WillReturnRows(rows)
			},
			expectedNames:   nil,
			expectedErr:     sql.ErrTxDone,
			expectedErrText: "",
		},
	}
}

func mockNameRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{nameColumn})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}

func helperRequireNamesResult(
	t *testing.T,
	actual []string,
	actualErr error,
	testCase dbTestCase,
) {
	t.Helper()

	if testCase.expectedErr != nil {
		require.ErrorIs(t, actualErr, testCase.expectedErr)
		require.Nil(t, actual)

		return
	}

	if testCase.expectedErrText != "" {
		require.ErrorContains(t, actualErr, testCase.expectedErrText)
		require.Nil(t, actual)

		return
	}

	require.NoError(t, actualErr)
	require.Equal(t, testCase.expectedNames, actual)
}
