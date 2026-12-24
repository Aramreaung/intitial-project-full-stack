package shared

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newHealthHandlerTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, sqlMock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		sqlMock.ExpectClose()
		assert.NoError(t, sqlDB.Close())
		assert.NoError(t, sqlMock.ExpectationsWereMet())
	})

	return db, sqlMock
}

func performHealthCheck(
	t *testing.T,
	check gin.HandlerFunc,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/health", check)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	router.ServeHTTP(recorder, request)

	return recorder
}

func TestHealthHandlerCheckHealthy(t *testing.T) {
	db, sqlMock := newHealthHandlerTestDB(t)
	sqlMock.ExpectPing()

	recorder := performHealthCheck(t, NewHealthHandler(db).Check)
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"status":"healthy","database":"connected"}`, recorder.Body.String())
	assert.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestHealthHandlerCheckDatabaseUnavailable(t *testing.T) {
	db, sqlMock := newHealthHandlerTestDB(t)
	sqlMock.ExpectPing().WillReturnError(errors.New("database unavailable"))

	recorder := performHealthCheck(t, NewHealthHandler(db).Check)
	assert.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.JSONEq(t, `{"status":"unhealthy","database":"unavailable"}`, recorder.Body.String())
	assert.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestHealthHandlerLive(t *testing.T) {
	recorder := performHealthCheck(t, NewHealthHandler(nil).Live)
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"status":"alive"}`, recorder.Body.String())
}

func TestHealthHandlerReadyWithNilDatabase(t *testing.T) {
	recorder := performHealthCheck(t, NewHealthHandler(nil).Ready)
	assert.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.JSONEq(t, `{"status":"unhealthy","database":"unavailable"}`, recorder.Body.String())
}
