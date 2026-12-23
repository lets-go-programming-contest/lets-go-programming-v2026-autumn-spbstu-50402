package db_test

import (
	"errors"
	"slices"
	"strings"
	"task-6/internal/db"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

var (
	errConnectionFailed = errors.New("connection failed")
	errReadFailed       = errors.New("read failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT name FROM users", db.DBService.GetNames, []string{"Mirat", "Ivan", "Mirat"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Mirat", "Ivan"})
}

func testNames(t *testing.T, sqlQuery string, fetch func(db.DBService) ([]string, error), names []string) {
	t.Helper()

	newRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"name"})
	}

	rows := newRows()
	for _, name := range names {
		rows.AddRow(name)
	}

	tests := []struct {
		name      string
		rows      *sqlmock.Rows
		queryErr  error
		want      []string
		errPrefix string
	}{
		{
			name: "returns names in query order",
			rows: rows,
			want: names,
		},
		{
			name: "empty result",
			rows: newRows(),
		},
		{
			name:      "query error",
			queryErr:  errConnectionFailed,
			errPrefix: "db query: ",
		},
		{
			name:      "scan error",
			rows:      newRows().AddRow(nil),
			errPrefix: "rows scanning: ",
		},
		{
			name:      "row error",
			rows:      newRows().AddRow("Ivan").AddRow("Mirat").RowError(1, errReadFailed),
			errPrefix: "rows error: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()

			query := mock.ExpectQuery(sqlQuery)
			if tt.queryErr != nil {
				query.WillReturnError(tt.queryErr)
			} else {
				query.WillReturnRows(tt.rows).RowsWillBeClosed()
			}

			got, err := fetch(db.New(conn))
			if tt.errPrefix == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.HasPrefix(err.Error(), tt.errPrefix) {
				t.Fatalf("expected error starting with %q, got %v", tt.errPrefix, err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
	}
}
