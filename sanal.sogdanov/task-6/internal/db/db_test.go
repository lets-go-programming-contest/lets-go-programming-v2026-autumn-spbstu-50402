package db_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/KuzRK/task-6/internal/db"
)

var (
	errQueryUnavailable = errors.New("database unavailable")
	errReadNextRow      = errors.New("failed to read the next row")
)

type namesMethod struct {
	name  string
	query string
	call  func(db.DBService) ([]string, error)
	names []string
}

func TestDBServiceNames(t *testing.T) {
	t.Parallel()

	methods := []namesMethod{
		{
			name:  "GetNames",
			query: "SELECT name FROM users",
			call:  db.DBService.GetNames,
			names: []string{"Dima", "Egor", "Anna", "Dima"},
		},
		{
			name:  "GetUniqueNames",
			query: "SELECT DISTINCT name FROM users",
			call:  db.DBService.GetUniqueNames,
			names: []string{"Dima", "Egor", "Anna"},
		},
	}

	for index := range methods {
		method := methods[index]
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			method.testResults(t)
			method.testErrors(t)
		})
	}
}

func (method namesMethod) testResults(t *testing.T) {
	t.Helper()

	results := []struct {
		name  string
		names []string
	}{
		{name: "with rows", names: method.names},
		{name: "empty result", names: nil},
	}

	for index := range results {
		result := results[index]
		t.Run(result.name, func(t *testing.T) {
			t.Parallel()

			service, query := helperMockQuery(t, method.query)
			rows := sqlmock.NewRows([]string{"name"})

			for _, name := range result.names {
				rows.AddRow(name)
			}

			query.WillReturnRows(rows).RowsWillBeClosed()

			got, err := method.call(service)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, result.names) {
				t.Errorf("names = %#v, want %#v", got, result.names)
			}
		})
	}
}

func (method namesMethod) testErrors(t *testing.T) {
	t.Helper()

	failures := []struct {
		name      string
		setup     func(*sqlmock.ExpectedQuery)
		wantErr   error
		errPrefix string
	}{
		{
			name: "query error",
			setup: func(query *sqlmock.ExpectedQuery) {
				query.WillReturnError(errQueryUnavailable)
			},
			wantErr:   errQueryUnavailable,
			errPrefix: "db query:",
		},
		{
			name: "scan error",
			setup: func(query *sqlmock.ExpectedQuery) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
				query.WillReturnRows(rows).RowsWillBeClosed()
			},
			wantErr:   nil,
			errPrefix: "rows scanning:",
		},
		{
			name: "iteration error",
			setup: func(query *sqlmock.ExpectedQuery) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Dima").
					AddRow("Egor").
					RowError(1, errReadNextRow)
				query.WillReturnRows(rows).RowsWillBeClosed()
			},
			wantErr:   errReadNextRow,
			errPrefix: "rows error:",
		},
	}

	for index := range failures {
		failure := failures[index]
		t.Run(failure.name, func(t *testing.T) {
			t.Parallel()

			service, query := helperMockQuery(t, method.query)
			failure.setup(query)

			got, err := method.call(service)
			if err == nil || !strings.HasPrefix(err.Error(), failure.errPrefix) {
				t.Fatalf("error = %v, want prefix %q", err, failure.errPrefix)
			}

			if failure.wantErr != nil && !errors.Is(err, failure.wantErr) {
				t.Errorf("error = %v, want wrapped %v", err, failure.wantErr)
			}

			if got != nil {
				t.Errorf("names = %#v, want nil", got)
			}
		})
	}
}

func helperMockQuery(t *testing.T, sql string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("create SQL mock: %v", err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()

		if err := conn.Close(); err != nil {
			t.Errorf("close SQL mock: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("SQL expectations: %v", err)
		}
	})

	return db.New(conn), mock.ExpectQuery(sql).WithoutArgs()
}
