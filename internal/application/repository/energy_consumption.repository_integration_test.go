package repository

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/model"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/view"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormschema "gorm.io/gorm/schema"
)

func TestGetDailyEnergyConsumptionsBetweenDates_PostgresIntegration(t *testing.T) {
	database := openIntegrationDatabase(t)

	require.NoError(t, database.AutoMigrate(&model.EnergyConsumption{}))
	readings := []model.EnergyConsumption{
		{Id: uuid.New(), DeviceId: 7, Consumption: 1.5, CreatedAt: date("2025-03-01T01:00:00Z")},
		{Id: uuid.New(), DeviceId: 7, Consumption: 2.5, CreatedAt: date("2025-03-01T23:59:00Z")},
		{Id: uuid.New(), DeviceId: 7, Consumption: 4, CreatedAt: date("2025-03-02T00:00:00Z")},
		{Id: uuid.New(), DeviceId: 7, Consumption: 8, CreatedAt: date("2025-03-03T00:00:00Z")},
		{Id: uuid.New(), DeviceId: 8, Consumption: 9, CreatedAt: date("2025-03-01T12:00:00Z")},
	}
	require.NoError(t, database.Create(&readings).Error)

	repo := NewEnergyConsumptionRepository(database)
	result, err := repo.GetDailyEnergyConsumptionsBetweenDates(
		context.Background(),
		[]int{7},
		date("2025-03-01T00:00:00Z"),
		date("2025-03-02T00:00:00Z"),
	)

	require.NoError(t, err)
	require.Equal(t, []view.DailyEnergyConsumption{
		{MeterID: 7, Date: date("2025-03-01T00:00:00Z"), TotalConsumption: 4},
		{MeterID: 7, Date: date("2025-03-02T00:00:00Z"), TotalConsumption: 4},
	}, result)
}

func openIntegrationDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run Postgres integration tests")
	}

	baseURL, err := url.Parse(dsn)
	require.NoError(t, err)
	require.NotEmpty(t, baseURL.Scheme)
	require.NotEmpty(t, baseURL.Host)

	baseDatabase, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn, DriverName: "pgx"}), &gorm.Config{})
	require.NoError(t, err)

	schema := fmt.Sprintf("consumption_test_%x", time.Now().UnixNano())
	require.NoError(t, baseDatabase.Exec("CREATE SCHEMA "+schema).Error)

	var testDatabase *gorm.DB
	t.Cleanup(func() {
		if testDatabase != nil {
			testSQL, err := testDatabase.DB()
			if err != nil {
				t.Errorf("get test database connection: %v", err)
			} else if err := testSQL.Close(); err != nil {
				t.Errorf("close test database connection: %v", err)
			}
		}

		if err := baseDatabase.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Errorf("drop test schema: %v", err)
		}
		baseSQL, err := baseDatabase.DB()
		if err != nil {
			t.Errorf("get base database connection: %v", err)
		} else if err := baseSQL.Close(); err != nil {
			t.Errorf("close base database connection: %v", err)
		}
	})

	scopedURL := *baseURL
	query := scopedURL.Query()
	query.Set("search_path", schema)
	scopedURL.RawQuery = query.Encode()
	testDatabase, err = gorm.Open(
		postgres.New(postgres.Config{DSN: scopedURL.String(), DriverName: "pgx"}),
		&gorm.Config{NamingStrategy: gormschema.NamingStrategy{SingularTable: true}},
	)
	require.NoError(t, err)

	return testDatabase
}

func date(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed.UTC()
}
