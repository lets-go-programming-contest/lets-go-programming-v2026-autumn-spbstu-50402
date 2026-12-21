package db_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/L1sa620/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

var (
	errQuery     = errors.New("connection failed")
	errIteration = errors.New("interrupted read")
	errClose     = errors.New("failed to close rows")
)

type namesCase struct {
	name       string
	rows       *sqlmock.Rows
	queryErr   error
	want       []string
	wantPrefix string
	wantCause  error
}

func casesCommonNames() []namesCase {
	return []namesCase{
		{
			name: "preserve_name_values",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("").AddRow("  Ada  ").AddRow([]byte("София")),
			want: []string{"", "  Ada  ", "София"},
		},
		{
			name:       "query_error",
			queryErr:   errQuery,
			wantPrefix: "db query:",
			wantCause:  errQuery,
		},
		{
			name:       "scan_error",
			rows:       sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow(nil),
			wantPrefix: "rows scanning:",
		},
		{
			name:       "iteration_error",
			rows:       sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Zoe").RowError(1, errIteration),
			wantPrefix: "rows error:",
			wantCause:  errIteration,
		},
		{
			name:       "close_error_after_last_row",
			rows:       sqlmock.NewRows([]string{"name"}).AddRow("Ada").CloseError(errClose),
			wantPrefix: "rows error:",
			wantCause:  errClose,
		},
	}
}

func casesGetNames() []namesCase {
	return append(casesCommonNames(), namesCase{
		name: "keep_duplicates",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("Zoe").AddRow("Ada").AddRow("Zoe"),
		want: []string{"Zoe", "Ada", "Zoe"},
	})
}

func casesGetUniqueNames() []namesCase {
	return append(casesCommonNames(), namesCase{
		name: "distinct_names_in_query_order",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("Zoe").AddRow("Ada"),
		want: []string{"Zoe", "Ada"},
	})
}

func TestNew(t *testing.T) {
	t.Parallel()

	conn := new(sql.DB)
	service := db.New(conn)
	require.Same(t, conn, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range casesGetNames() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := helperDB(t, namesQuery, tc.queryErr, tc.rows)
			got, err := service.GetNames()
			helperCheckNames(t, tc, got, err)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, tc := range casesGetUniqueNames() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := helperDB(t, uniqueNamesQuery, tc.queryErr, tc.rows)
			got, err := service.GetUniqueNames()
			helperCheckNames(t, tc, got, err)
		})
	}
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	service := helperDB(t, namesQuery, nil, sqlmock.NewRows([]string{"name"}))
	got, err := service.GetNames()
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestGetUniqueNamesEmpty(t *testing.T) {
	t.Parallel()

	service := helperDB(t, uniqueNamesQuery, nil, sqlmock.NewRows([]string{"name"}))
	got, err := service.GetUniqueNames()
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestGetNamesAfterScanError(t *testing.T) {
	t.Parallel()

	service := helperDBForRetry(t, namesQuery)
	got, err := service.GetNames()
	require.ErrorContains(t, err, "rows scanning:")
	require.Nil(t, got)

	got, err = service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"Grace"}, got)
}

func TestGetUniqueNamesAfterScanError(t *testing.T) {
	t.Parallel()

	service := helperDBForRetry(t, uniqueNamesQuery)
	got, err := service.GetUniqueNames()
	require.ErrorContains(t, err, "rows scanning:")
	require.Nil(t, got)

	got, err = service.GetUniqueNames()
	require.NoError(t, err)
	require.Equal(t, []string{"Grace"}, got)
}

func helperDBForRetry(t *testing.T, query string) db.DBService {
	t.Helper()

	broken := sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow(nil).AddRow("Zoe")
	fresh := sqlmock.NewRows([]string{"name"}).AddRow("Grace")

	return helperDB(t, query, nil, broken, fresh)
}

func helperDB(t *testing.T, query string, queryErr error, results ...*sqlmock.Rows) db.DBService {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	if queryErr != nil {
		mock.ExpectQuery(query).WillReturnError(queryErr)
	} else {
		for _, rows := range results {
			mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()
		}
	}

	return db.New(conn)
}

func helperCheckNames(t *testing.T, tc namesCase, got []string, err error) {
	t.Helper()

	if tc.wantPrefix == "" {
		require.NoError(t, err)
		require.Equal(t, tc.want, got)

		return
	}

	require.Error(t, err)
	require.True(t, strings.HasPrefix(err.Error(), tc.wantPrefix), "expected prefix %q, got %v", tc.wantPrefix, err)
	require.Nil(t, got)

	if tc.wantCause != nil {
		require.ErrorIs(t, err, tc.wantCause)
	}
}
