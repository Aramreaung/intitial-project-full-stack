package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/COPXD/product-service/config"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
)

func TestConnectReturnsErrorWhenDatabaseIsUnavailable(t *testing.T) {
	db, err := Connect(&config.Config{
		DBHost:     "127.0.0.1",
		DBPort:     "1",
		DBUser:     "test",
		DBPassword: "test",
		DBName:     "test",
		DBSSLMode:  "disable",
	})

	require.Error(t, err)
	assert.Nil(t, db)
	assert.Contains(t, err.Error(), "database ping failed")
}

func TestConnectWithDialectorConfiguresConnectionPool(t *testing.T) {
	sqlDB, sqlMock := newTestSQLDB(t)

	sqlMock.ExpectPing()

	cfg := &config.Config{
		DBMaxOpenConns:    7,
		DBMaxIdleConns:    1,
		DBConnMaxLifetime: 12,
		DBConnMaxIdleTime: 6,
	}

	db, err := connectWithDialector(
		postgres.New(postgres.Config{Conn: sqlDB}),
		cfg,
	)

	require.NoError(t, err)
	require.NotNil(t, db)

	connection, err := db.DB()
	require.NoError(t, err)

	assert.Equal(t, 7, connection.Stats().MaxOpenConnections)

	conn, err := connection.Conn(context.Background())
	require.NoError(t, err)

	require.NoError(t, conn.Close())

	assert.Equal(t, 1, connection.Stats().Idle)

	sqlMock.ExpectClose()
	require.NoError(t, connection.Close())
}

func TestConnectWithDialectorReturnsPingError(t *testing.T) {
	sqlDB, sqlMock := newTestSQLDB(t)

	pingErr := errors.New("database unavailable")

	sqlMock.ExpectPing().WillReturnError(pingErr)
	sqlMock.ExpectClose()

	cfg := &config.Config{
		DBMaxOpenConns:    7,
		DBMaxIdleConns:    1,
		DBConnMaxLifetime: 12,
		DBConnMaxIdleTime: 6,
	}

	db, err := connectWithDialector(
		postgres.New(postgres.Config{Conn: sqlDB}),
		cfg,
	)

	require.ErrorIs(t, err, pingErr)
	assert.Contains(t, err.Error(), "database ping failed")
	assert.Nil(t, db)
}

func newTestSQLDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, sqlMock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = sqlDB.Close()
		assert.NoError(t, sqlMock.ExpectationsWereMet())
	})

	return sqlDB, sqlMock
}
