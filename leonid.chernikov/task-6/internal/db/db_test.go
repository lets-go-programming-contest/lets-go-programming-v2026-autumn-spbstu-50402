package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"task-6/internal/db"
)

var errExpected = errors.New("expected error")

type testCase struct {
	name       string
	rows       *sqlmock.Rows
	queryError error
	expected   []string
	errorText  string
}

func makeTestCases(names []string) []testCase {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows.AddRow(name)
	}

	return []testCase{
		{
			name:       "success",
			rows:       rows,
			queryError: nil,
			expected:   names,
			errorText:  "",
		},
		{
			name:       "empty",
			rows:       sqlmock.NewRows([]string{"name"}),
			queryError: nil,
			expected:   nil,
			errorText:  "",
		},
		{
			name:       "query error",
			rows:       nil,
			queryError: errExpected,
			expected:   nil,
			errorText:  "db query:",
		},
		{
			name:       "scan error",
			rows:       sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryError: nil,
			expected:   nil,
			errorText:  "rows scanning:",
		},
		{
			name: "rows error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("PIvan").
				RowError(0, errExpected),
			queryError: nil,
			expected:   nil,
			errorText:  "rows error:",
		},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT name FROM users",
		[]string{"PIvan", "Lia", "PIvan"}, false)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT DISTINCT name FROM users",
		[]string{"PIvan", "Lia"}, true)
}

func testNames(
	t *testing.T,
	query string,
	expected []string,
	unique bool,
) {
	t.Helper()

	for _, testCase := range makeTestCases(expected) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			service := db.New(mockDB)

			expectation := mock.ExpectQuery("^" + query + "$")

			if testCase.queryError != nil {
				expectation.WillReturnError(testCase.queryError)
			} else {
				expectation.WillReturnRows(testCase.rows)
			}

			mock.ExpectClose()

			t.Cleanup(func() {
				require.NoError(t, mockDB.Close())
				require.NoError(t, mock.ExpectationsWereMet())
			})

			var result []string

			if unique {
				result, err = service.GetUniqueNames()
			} else {
				result, err = service.GetNames()
			}

			if testCase.errorText != "" {
				require.ErrorContains(t, err, testCase.errorText)
				require.Nil(t, result)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, result)
		})
	}
}
