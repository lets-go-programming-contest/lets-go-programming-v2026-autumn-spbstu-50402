package db //nolint:testpackage

import (
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowsFailed  = errors.New("rows failed")
)

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) { //nolint:ireturn
	t.Helper()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db, mock
}

func TestNew(t *testing.T) {
	t.Parallel()

	db, _ := newMockDB(t)

	service := New(db)

	assert.Same(t, db, service.DB)
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT name FROM users"

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob")

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Bob"}, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"})

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetNames()

		require.NoError(t, err)
		assert.Empty(t, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnError(errQueryFailed)

		got, err := New(db).GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		require.ErrorIs(t, err, errQueryFailed)
		assert.Contains(t, err.Error(), "db query")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow(nil)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "rows scanning")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, errRowsFailed)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetNames()

		require.Error(t, err)
		assert.Nil(t, got)
		require.ErrorIs(t, err, errRowsFailed)
		assert.Contains(t, err.Error(), "rows error")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT DISTINCT name FROM users"

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob")

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetUniqueNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Bob"}, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"})

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetUniqueNames()

		require.NoError(t, err)
		assert.Empty(t, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnError(errQueryFailed)

		got, err := New(db).GetUniqueNames()

		require.Error(t, err)
		assert.Nil(t, got)
		require.ErrorIs(t, err, errQueryFailed)
		assert.Contains(t, err.Error(), "db query")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow(nil)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetUniqueNames()

		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "rows scanning")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob").
			RowError(1, errRowsFailed)

		mock.ExpectQuery(regexp.QuoteMeta(query)).
			WillReturnRows(rows)

		got, err := New(db).GetUniqueNames()

		require.Error(t, err)
		assert.Nil(t, got)
		require.ErrorIs(t, err, errRowsFailed)
		assert.Contains(t, err.Error(), "rows error")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
