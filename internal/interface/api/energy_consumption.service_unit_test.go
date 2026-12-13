package api

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/consumptionreport"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/repository/repositoryfakes"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/view"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/log"
	"github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	log.L.InitLogger("error")
	os.Exit(m.Run())
}

func TestGetConsumptionMapsReportToHTTPResponse(t *testing.T) {
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	repo.GetDailyEnergyConsumptionsBetweenDatesReturns([]view.DailyEnergyConsumption{
		{MeterID: 1, Date: date("2025-01-02"), TotalConsumption: 4},
		{MeterID: 2, Date: date("2025-01-01"), TotalConsumption: 3},
	}, nil)
	handler := NewEnergyConsumptionService(consumptionreport.New(repo))

	response, err := handler.GetConsumption(context.Background(), GetConsumptionRequestObject{
		Params: GetConsumptionParams{
			MeterId:   []uint8{2, 1},
			StartDate: types.Date{Time: date("2025-01-01")},
			EndDate:   types.Date{Time: date("2025-01-02")},
			Period:    Daily,
		},
	})

	require.NoError(t, err)
	result, ok := response.(GetConsumption200JSONResponse)
	require.True(t, ok)
	require.Len(t, result.DataGraph, 2)
	assert.Equal(t, []string{"January 1, 2025", "January 2, 2025"}, result.Period)
	assert.Equal(t, uint8(2), result.DataGraph[0].MeterId)
	assert.Equal(t, []float32{3, 0}, result.DataGraph[0].Active)
	assert.NotEmpty(t, result.DataGraph[0].Address)
	assert.Equal(t, uint8(1), result.DataGraph[1].MeterId)
	assert.Equal(t, []float32{0, 4}, result.DataGraph[1].Active)
	require.Equal(t, 1, repo.GetDailyEnergyConsumptionsBetweenDatesCallCount())
	_, meterIDs, _, _ := repo.GetDailyEnergyConsumptionsBetweenDatesArgsForCall(0)
	assert.Equal(t, []uint8{2, 1}, meterIDs)
}

func TestGetConsumptionMapsInvalidRangeToClientError(t *testing.T) {
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	handler := NewEnergyConsumptionService(consumptionreport.New(repo))

	response, err := handler.GetConsumption(context.Background(), GetConsumptionRequestObject{
		Params: GetConsumptionParams{
			MeterId:   []uint8{1},
			StartDate: types.Date{Time: date("2025-01-02")},
			EndDate:   types.Date{Time: date("2025-01-01")},
			Period:    Daily,
		},
	})

	require.NoError(t, err)
	result, ok := response.(GetConsumption400JSONResponse)
	require.True(t, ok)
	assert.Equal(t, "A400", result.Code)
	assert.Zero(t, repo.GetDailyEnergyConsumptionsBetweenDatesCallCount())
}

func TestGetConsumptionMapsEmptyMeterIDsToClientError(t *testing.T) {
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	handler := NewEnergyConsumptionService(consumptionreport.New(repo))

	response, err := handler.GetConsumption(context.Background(), GetConsumptionRequestObject{
		Params: GetConsumptionParams{
			StartDate: types.Date{Time: date("2025-01-01")},
			EndDate:   types.Date{Time: date("2025-01-01")},
			Period:    Daily,
		},
	})

	require.NoError(t, err)
	result, ok := response.(GetConsumption400JSONResponse)
	require.True(t, ok)
	assert.Equal(t, "A400", result.Code)
	assert.Zero(t, repo.GetDailyEnergyConsumptionsBetweenDatesCallCount())
}

func TestGetConsumptionMapsRepositoryErrorToServerError(t *testing.T) {
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	repo.GetDailyEnergyConsumptionsBetweenDatesReturns(nil, errors.New("database unavailable"))
	handler := NewEnergyConsumptionService(consumptionreport.New(repo))

	response, err := handler.GetConsumption(context.Background(), GetConsumptionRequestObject{
		Params: GetConsumptionParams{
			MeterId:   []uint8{1},
			StartDate: types.Date{Time: date("2025-01-01")},
			EndDate:   types.Date{Time: date("2025-01-01")},
			Period:    Daily,
		},
	})

	require.Error(t, err)
	result, ok := response.(GetConsumption500JSONResponse)
	require.True(t, ok)
	assert.Equal(t, "A500", result.Code)
}

func date(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		panic(err)
	}
	return parsed
}
