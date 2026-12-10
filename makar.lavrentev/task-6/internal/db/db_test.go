package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Pilipchenok/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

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

	const query = "^SELECT name FROM users$"

	testCases := []struct {
		name         string
		setupMock    func(mock sqlmock.Sqlmock)
		expected     []string
		expectedErr  error
		errSubstring string
	}{
		{
			name: "returns names",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(mockNameRows([]string{"Alice", "Bob"}))
			},
			expected: []string{"Alice", "Bob"},
		},
		{
			name: "returns empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(mockNameRows(nil))
			},
			expected: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)
			},
			expectedErr:  sql.ErrConnDone,
			errSubstring: "db query",
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			errSubstring: "rows scanning",
		},
		{
			name: "rows error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := mockNameRows([]string{"Alice", "Bob"}).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedErr:  sql.ErrTxDone,
			errSubstring: "rows error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			testCase.setupMock(mock)

			service := db.New(mockDB)
			names, err := service.GetNames()

			assertNamesResult(t, names, err, testCase.expected, testCase.expectedErr, testCase.errSubstring)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "^SELECT DISTINCT name FROM users$"

	testCases := []struct {
		name         string
		setupMock    func(mock sqlmock.Sqlmock)
		expected     []string
		expectedErr  error
		errSubstring string
	}{
		{
			name: "returns unique names",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(mockNameRows([]string{"Alice", "Bob"}))
			},
			expected: []string{"Alice", "Bob"},
		},
		{
			name: "returns empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(mockNameRows(nil))
			},
			expected: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)
			},
			expectedErr:  sql.ErrConnDone,
			errSubstring: "db query",
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			errSubstring: "rows scanning",
		},
		{
			name: "rows error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := mockNameRows([]string{"Alice", "Bob"}).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedErr:  sql.ErrTxDone,
			errSubstring: "rows error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			testCase.setupMock(mock)

			service := db.New(mockDB)
			names, err := service.GetUniqueNames()

			assertNamesResult(t, names, err, testCase.expected, testCase.expectedErr, testCase.errSubstring)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func mockNameRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}

func assertNamesResult(
	t *testing.T,
	actual []string,
	actualErr error,
	expected []string,
	expectedErr error,
	errSubstring string,
) {
	t.Helper()

	if expectedErr != nil {
		require.ErrorIs(t, actualErr, expectedErr)
		require.ErrorContains(t, actualErr, errSubstring)
		require.Nil(t, actual)

		return
	}

	if errSubstring != "" {
		require.ErrorContains(t, actualErr, errSubstring)
		require.Nil(t, actual)

		return
	}

	require.NoError(t, actualErr)
	require.Equal(t, expected, actual)
}
