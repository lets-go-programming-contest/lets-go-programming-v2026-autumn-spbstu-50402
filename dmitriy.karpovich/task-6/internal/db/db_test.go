package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/voyadger01/task-6/internal/db"
)

const (
	nameColumn  = "name"
	firstUser   = "Alice"
	secondUser  = "Bob"
	queryErrMsg = "db query"
	scanErrMsg  = "rows scanning"
	rowsErrMsg  = "rows error"
)

type dbFixture struct {
	db   *sql.DB
	mock sqlmock.Sqlmock
}

func TestNew(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)

	service := db.New(fixture.db)

	require.Same(t, fixture.db, service.DB)
}

func TestGetNamesReturnsNames(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	fixture.mock.ExpectQuery("^SELECT name FROM users$").
		WillReturnRows(mockNameRows([]string{firstUser, secondUser}))

	service := db.New(fixture.db)
	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{firstUser, secondUser}, names)
}

func TestGetNamesReturnsEmptyResult(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	fixture.mock.ExpectQuery("^SELECT name FROM users$").
		WillReturnRows(mockNameRows(nil))

	service := db.New(fixture.db)
	names, err := service.GetNames()

	require.NoError(t, err)
	require.Nil(t, names)
}

func TestGetNamesReturnsQueryError(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	fixture.mock.ExpectQuery("^SELECT name FROM users$").
		WillReturnError(sql.ErrConnDone)

	service := db.New(fixture.db)
	names, err := service.GetNames()

	require.ErrorIs(t, err, sql.ErrConnDone)
	require.ErrorContains(t, err, queryErrMsg)
	require.Nil(t, names)
}

func TestGetNamesReturnsScanError(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
	fixture.mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)

	service := db.New(fixture.db)
	names, err := service.GetNames()

	require.ErrorContains(t, err, scanErrMsg)
	require.Nil(t, names)
}

func TestGetNamesReturnsRowsError(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	rows := mockNameRows([]string{firstUser, secondUser}).RowError(1, sql.ErrTxDone)
	fixture.mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)

	service := db.New(fixture.db)
	names, err := service.GetNames()

	require.ErrorIs(t, err, sql.ErrTxDone)
	require.ErrorContains(t, err, rowsErrMsg)
	require.Nil(t, names)
}

func TestGetUniqueNamesReturnsUniqueNames(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	fixture.mock.ExpectQuery("^SELECT DISTINCT name FROM users$").
		WillReturnRows(mockNameRows([]string{firstUser, secondUser}))

	service := db.New(fixture.db)
	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{firstUser, secondUser}, names)
}

func TestGetUniqueNamesReturnsEmptyResult(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	fixture.mock.ExpectQuery("^SELECT DISTINCT name FROM users$").
		WillReturnRows(mockNameRows(nil))

	service := db.New(fixture.db)
	names, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Nil(t, names)
}

func TestGetUniqueNamesReturnsQueryError(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	fixture.mock.ExpectQuery("^SELECT DISTINCT name FROM users$").
		WillReturnError(sql.ErrConnDone)

	service := db.New(fixture.db)
	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, sql.ErrConnDone)
	require.ErrorContains(t, err, queryErrMsg)
	require.Nil(t, names)
}

func TestGetUniqueNamesReturnsScanError(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
	fixture.mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)

	service := db.New(fixture.db)
	names, err := service.GetUniqueNames()

	require.ErrorContains(t, err, scanErrMsg)
	require.Nil(t, names)
}

func TestGetUniqueNamesReturnsRowsError(t *testing.T) {
	t.Parallel()

	fixture := newMockDB(t)
	rows := mockNameRows([]string{firstUser, secondUser}).RowError(1, sql.ErrTxDone)
	fixture.mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)

	service := db.New(fixture.db)
	names, err := service.GetUniqueNames()

	require.ErrorIs(t, err, sql.ErrTxDone)
	require.ErrorContains(t, err, rowsErrMsg)
	require.Nil(t, names)
}

func newMockDB(t *testing.T) *dbFixture {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return &dbFixture{db: mockDB, mock: mock}
}

func mockNameRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{nameColumn})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}
