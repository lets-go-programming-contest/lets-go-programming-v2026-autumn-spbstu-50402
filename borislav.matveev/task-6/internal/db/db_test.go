package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/L1sa620/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery     = errors.New("connection failed")
	errIteration = errors.New("interrupted read")
)

type fixture struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return fixture{service: db.New(conn), mock: mock}
}

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		read  func(db.DBService) ([]string, error)
		names []string
	}{
		{"GetNames", "SELECT name FROM users", db.DBService.GetNames, []string{"Zoe", "Ada", "Zoe"}},
		{"GetUniqueNames", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Zoe", "Ada"}},
	}

	for _, method := range methods {
		t.Run(method.name+"/rows", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			rows := sqlmock.NewRows([]string{"name"})

			for _, name := range method.names {
				rows.AddRow(name)
			}

			f.mock.ExpectQuery(method.query).WillReturnRows(rows).RowsWillBeClosed()

			got, err := method.read(f.service)
			require.NoError(t, err)
			require.Equal(t, method.names, got)
		})
		t.Run(method.name+"/empty", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.mock.ExpectQuery(method.query).WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

			got, err := method.read(f.service)
			require.NoError(t, err)
			require.Nil(t, got)
		})
		t.Run(method.name+"/query_error", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)

			f.mock.ExpectQuery(method.query).WillReturnError(errQuery)

			got, err := method.read(f.service)
			require.ErrorIs(t, err, errQuery)
			require.ErrorContains(t, err, "db query:")
			require.Nil(t, got)
		})
		t.Run(method.name+"/scan_error", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			rows := sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow(nil)
			f.mock.ExpectQuery(method.query).WillReturnRows(rows).RowsWillBeClosed()

			got, err := method.read(f.service)
			require.ErrorContains(t, err, "rows scanning:")
			require.Nil(t, got)
		})
		t.Run(method.name+"/iteration_error", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)

			rows := sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Zoe").RowError(1, errIteration)
			f.mock.ExpectQuery(method.query).WillReturnRows(rows).RowsWillBeClosed()

			got, err := method.read(f.service)
			require.ErrorIs(t, err, errIteration)
			require.ErrorContains(t, err, "rows error:")
			require.Nil(t, got)
		})
	}
}
