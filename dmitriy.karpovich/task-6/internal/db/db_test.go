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
	queryErrMsg = "db query"
	scanErrMsg  = "rows scanning"
	rowsErrMsg  = "rows error"
)

const (
	firstUserName  = "Alice"
	secondUserName = "Bob"
)

type dbFixture struct {
	db   *sql.DB
	mock sqlmock.Sqlmock
}

func TestNew(t *testing.T) {
	t.Parallel()

	fixture := helperNewMockDB(t)

	service := db.New(fixture.db)

	require.Same(t, fixture.db, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	expectedNames := []string{firstUserName, secondUserName}

	tests := []struct {
		name          string
		prepare       func(sqlmock.Sqlmock)
		want          []string
		wantErr       error
		wantErrPrefix string
	}{
		{
			name: "returns names",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT name FROM users$").
					WillReturnRows(helperMockNameRows(expectedNames))
			},
			want:          expectedNames,
			wantErr:       nil,
			wantErrPrefix: "",
		},
		{
			name: "returns empty result",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT name FROM users$").
					WillReturnRows(helperMockNameRows(nil))
			},
			want:          nil,
			wantErr:       nil,
			wantErrPrefix: "",
		},
		{
			name: "returns query error",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT name FROM users$").
					WillReturnError(sql.ErrConnDone)
			},
			want:          nil,
			wantErr:       sql.ErrConnDone,
			wantErrPrefix: queryErrMsg,
		},
		{
			name: "returns scan error",
			prepare: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			want:          nil,
			wantErr:       nil,
			wantErrPrefix: scanErrMsg,
		},
		{
			name: "returns rows error",
			prepare: func(mock sqlmock.Sqlmock) {
				rows := helperMockNameRows(expectedNames).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery("^SELECT name FROM users$").WillReturnRows(rows)
			},
			want:          nil,
			wantErr:       sql.ErrTxDone,
			wantErrPrefix: rowsErrMsg,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := helperNewMockDB(t)
			test.prepare(fixture.mock)

			service := db.New(fixture.db)
			got, err := service.GetNames()

			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
			}

			if test.wantErrPrefix != "" {
				require.ErrorContains(t, err, test.wantErrPrefix)
			}

			if test.wantErr != nil || test.wantErrPrefix != "" {
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	expectedNames := []string{firstUserName, secondUserName}

	tests := []struct {
		name          string
		prepare       func(sqlmock.Sqlmock)
		want          []string
		wantErr       error
		wantErrPrefix string
	}{
		{
			name: "returns unique names",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").
					WillReturnRows(helperMockNameRows(expectedNames))
			},
			want:          expectedNames,
			wantErr:       nil,
			wantErrPrefix: "",
		},
		{
			name: "returns empty result",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").
					WillReturnRows(helperMockNameRows(nil))
			},
			want:          nil,
			wantErr:       nil,
			wantErrPrefix: "",
		},
		{
			name: "returns query error",
			prepare: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").
					WillReturnError(sql.ErrConnDone)
			},
			want:          nil,
			wantErr:       sql.ErrConnDone,
			wantErrPrefix: queryErrMsg,
		},
		{
			name: "returns scan error",
			prepare: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{nameColumn}).AddRow(nil)
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			want:          nil,
			wantErr:       nil,
			wantErrPrefix: scanErrMsg,
		},
		{
			name: "returns rows error",
			prepare: func(mock sqlmock.Sqlmock) {
				rows := helperMockNameRows(expectedNames).RowError(1, sql.ErrTxDone)
				mock.ExpectQuery("^SELECT DISTINCT name FROM users$").WillReturnRows(rows)
			},
			want:          nil,
			wantErr:       sql.ErrTxDone,
			wantErrPrefix: rowsErrMsg,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := helperNewMockDB(t)
			test.prepare(fixture.mock)

			service := db.New(fixture.db)
			got, err := service.GetUniqueNames()

			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
			}

			if test.wantErrPrefix != "" {
				require.ErrorContains(t, err, test.wantErrPrefix)
			}

			if test.wantErr != nil || test.wantErrPrefix != "" {
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func helperNewMockDB(t *testing.T) *dbFixture {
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

func helperMockNameRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{nameColumn})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}
