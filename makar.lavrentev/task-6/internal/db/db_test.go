package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Pilipchenok/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	nameColumn  = "name"
	firstUser   = "Alice"
	secondUser  = "Bob"
	queryErrMsg = "db query"
	scanErrMsg  = "rows scanning"
	rowsErrMsg  = "rows error"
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
				mock.ExpectQuery(query).WillReturnRows(mockNameRows([]string{firstUser, secondUser}))
			},
			expected:     []string{firstUser, secondUser},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			name: "returns empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(mockNameRows(nil))
			},
			expected:     nil,
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)
			},
			expected:     nil,
			expectedErr:  sql.ErrConnDone,
			errSubstring: queryErrMsg,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:     nil,
			expectedErr:  nil,
			errSubstring: scanErrMsg,
		},
		{
			name: rowsErrMsg,
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := mockNameRows([]string{firstUser, secondUser}).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:     nil,
			expectedErr:  sql.ErrTxDone,
			errSubstring: rowsErrMsg,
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
				mock.ExpectQuery(query).WillReturnRows(mockNameRows([]string{firstUser, secondUser}))
			},
			expected:     []string{firstUser, secondUser},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			name: "returns empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(mockNameRows(nil))
			},
			expected:     nil,
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)
			},
			expected:     nil,
			expectedErr:  sql.ErrConnDone,
			errSubstring: queryErrMsg,
		},
		{
			name: "scan error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:     nil,
			expectedErr:  nil,
			errSubstring: scanErrMsg,
		},
		{
			name: rowsErrMsg,
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := mockNameRows([]string{firstUser, secondUser}).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected:     nil,
			expectedErr:  sql.ErrTxDone,
			errSubstring: rowsErrMsg,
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
	rows := sqlmock.NewRows([]string{nameColumn})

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
