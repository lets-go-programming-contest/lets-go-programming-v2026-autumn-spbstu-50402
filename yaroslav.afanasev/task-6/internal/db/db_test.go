package db_test

import (
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	db "github.com/Jaroslaw-super1/task-6/internal/db"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowsFailed  = errors.New("rows failed")
)

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) { //nolint:ireturn
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	return sqlDB, mock
}

func TestNew(t *testing.T) {
	t.Parallel()

	sqlDB, _ := newMockDB(t)

	service := db.New(sqlDB)

	assert.Same(t, sqlDB, service.DB)
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT name FROM users"

	tests := []struct {
		name       string
		setup      func(mock sqlmock.Sqlmock)
		wantNames  []string
		wantEmpty  bool
		wantErr    error
		wantErrMsg string
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"),
				)
			},
			wantNames: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
					sqlmock.NewRows([]string{"name"}),
				)
			},
			wantEmpty: true,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnError(errQueryFailed)
			},
			wantErr:    errQueryFailed,
			wantErrMsg: "db query",
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow(nil),
				)
			},
			wantErrMsg: "rows scanning",
		},
		{
			name: "rows error",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").AddRow("Bob").RowError(1, errRowsFailed)
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)
			},
			wantErr:    errRowsFailed,
			wantErrMsg: "rows error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock := newMockDB(t)
			tt.setup(mock)

			got, err := db.New(sqlDB).GetNames()

			switch {
			case tt.wantErr != nil:
				assert.Nil(t, got)
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantErrMsg != "":
				assert.Nil(t, got)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantEmpty:
				require.NoError(t, err)
				assert.Empty(t, got)
			default:
				require.NoError(t, err)
				assert.Equal(t, tt.wantNames, got)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT DISTINCT name FROM users"

	tests := []struct {
		name       string
		setup      func(mock sqlmock.Sqlmock)
		wantNames  []string
		wantEmpty  bool
		wantErr    error
		wantErrMsg string
	}{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"),
				)
			},
			wantNames: []string{"Alice", "Bob"},
		},
		{
			name: "empty result",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
					sqlmock.NewRows([]string{"name"}),
				)
			},
			wantEmpty: true,
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnError(errQueryFailed)
			},
			wantErr:    errQueryFailed,
			wantErrMsg: "db query",
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow(nil),
				)
			},
			wantErrMsg: "rows scanning",
		},
		{
			name: "rows error",
			setup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").AddRow("Bob").RowError(1, errRowsFailed)
				mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)
			},
			wantErr:    errRowsFailed,
			wantErrMsg: "rows error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock := newMockDB(t)
			tt.setup(mock)

			got, err := db.New(sqlDB).GetUniqueNames()

			switch {
			case tt.wantErr != nil:
				assert.Nil(t, got)
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantErrMsg != "":
				assert.Nil(t, got)
				require.ErrorContains(t, err, tt.wantErrMsg)
			case tt.wantEmpty:
				require.NoError(t, err)
				assert.Empty(t, got)
			default:
				require.NoError(t, err)
				assert.Equal(t, tt.wantNames, got)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
