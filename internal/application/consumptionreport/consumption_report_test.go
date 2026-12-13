package consumptionreport

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/repository/repositoryfakes"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateDailyReportIncludesMissingMetersAndPreservesRequestedOrder(t *testing.T) {
	startDate := date("2025-07-01")
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	repo.GetDailyEnergyConsumptionsBetweenDatesReturns([]view.DailyEnergyConsumption{
		{MeterID: 8, Date: date("2025-07-02"), TotalConsumption: 4},
		{MeterID: 3, Date: date("2025-07-01"), TotalConsumption: 2},
		{MeterID: 3, Date: date("2025-07-02"), TotalConsumption: 5},
	}, nil)

	report, err := New(repo).Generate(
		context.Background(),
		[]uint8{8, 3, 8, 5},
		startDate,
		date("2025-07-02"),
		Daily,
	)

	require.NoError(t, err)
	require.Len(t, report.Periods, 2)
	require.Equal(t, []view.MeterConsumption{
		{MeterID: 8, Active: []float32{0, 4}},
		{MeterID: 3, Active: []float32{2, 5}},
		{MeterID: 5, Active: []float32{0, 0}},
	}, report.Meters)
	require.Equal(t, 1, repo.GetDailyEnergyConsumptionsBetweenDatesCallCount())
	_, meterIDs, calledStart, calledEnd := repo.GetDailyEnergyConsumptionsBetweenDatesArgsForCall(0)
	assert.Equal(t, []uint8{8, 3, 5}, meterIDs)
	assert.Equal(t, startDate, calledStart)
	assert.Equal(t, date("2025-07-02"), calledEnd)
}

func TestGenerateWeeklyReportUsesInclusiveNonOverlappingPeriods(t *testing.T) {
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	repo.GetDailyEnergyConsumptionsBetweenDatesReturns([]view.DailyEnergyConsumption{
		{MeterID: 1, Date: date("2025-06-01"), TotalConsumption: 1},
		{MeterID: 1, Date: date("2025-06-07"), TotalConsumption: 2},
		{MeterID: 1, Date: date("2025-06-08"), TotalConsumption: 4},
		{MeterID: 1, Date: date("2025-06-09"), TotalConsumption: 8},
	}, nil)

	report, err := New(repo).Generate(
		context.Background(),
		[]uint8{1},
		date("2025-06-01"),
		date("2025-06-09"),
		Weekly,
	)

	require.NoError(t, err)
	require.Equal(t, []view.ConsumptionPeriod{
		{StartDate: date("2025-06-01"), EndDate: date("2025-06-07")},
		{StartDate: date("2025-06-08"), EndDate: date("2025-06-09")},
	}, report.Periods)
	assert.Equal(t, []float32{3, 12}, report.Meters[0].Active)
}

func TestGenerateMonthlyReportClampsFromOriginalAnchor(t *testing.T) {
	tests := []struct {
		name       string
		start      string
		end        string
		periods    []view.ConsumptionPeriod
		readings   []view.DailyEnergyConsumption
		wantTotals []float32
	}{
		{
			name:  "non-leap year",
			start: "2025-01-31",
			end:   "2025-03-31",
			periods: []view.ConsumptionPeriod{
				{StartDate: date("2025-01-31"), EndDate: date("2025-02-27")},
				{StartDate: date("2025-02-28"), EndDate: date("2025-03-30")},
				{StartDate: date("2025-03-31"), EndDate: date("2025-03-31")},
			},
			readings: []view.DailyEnergyConsumption{
				{MeterID: 1, Date: date("2025-01-31"), TotalConsumption: 1},
				{MeterID: 1, Date: date("2025-02-27"), TotalConsumption: 2},
				{MeterID: 1, Date: date("2025-02-28"), TotalConsumption: 4},
				{MeterID: 1, Date: date("2025-03-31"), TotalConsumption: 8},
			},
			wantTotals: []float32{3, 4, 8},
		},
		{
			name:  "leap year",
			start: "2024-01-31",
			end:   "2024-03-31",
			periods: []view.ConsumptionPeriod{
				{StartDate: date("2024-01-31"), EndDate: date("2024-02-28")},
				{StartDate: date("2024-02-29"), EndDate: date("2024-03-30")},
				{StartDate: date("2024-03-31"), EndDate: date("2024-03-31")},
			},
			readings: []view.DailyEnergyConsumption{
				{MeterID: 1, Date: date("2024-01-31"), TotalConsumption: 1},
				{MeterID: 1, Date: date("2024-02-28"), TotalConsumption: 2},
				{MeterID: 1, Date: date("2024-02-29"), TotalConsumption: 4},
				{MeterID: 1, Date: date("2024-03-31"), TotalConsumption: 8},
			},
			wantTotals: []float32{3, 4, 8},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
			repo.GetDailyEnergyConsumptionsBetweenDatesReturns(test.readings, nil)
			report, err := New(repo).Generate(
				context.Background(),
				[]uint8{1},
				date(test.start),
				date(test.end),
				Monthly,
			)

			require.NoError(t, err)
			require.Equal(t, test.periods, report.Periods)
			assert.Equal(t, test.wantTotals, report.Meters[0].Active)
		})
	}
}

func TestGenerateSingleDayReportIncludesThatDate(t *testing.T) {
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	repo.GetDailyEnergyConsumptionsBetweenDatesReturns([]view.DailyEnergyConsumption{
		{MeterID: 4, Date: date("2025-01-01"), TotalConsumption: 12},
	}, nil)

	report, err := New(repo).Generate(
		context.Background(),
		[]uint8{4},
		date("2025-01-01"),
		date("2025-01-01"),
		Daily,
	)

	require.NoError(t, err)
	require.Equal(t, []view.ConsumptionPeriod{
		{StartDate: date("2025-01-01"), EndDate: date("2025-01-01")},
	}, report.Periods)
	assert.Equal(t, []float32{12}, report.Meters[0].Active)
}

func TestGenerateRejectsInvalidInputsBeforeReading(t *testing.T) {
	tests := []struct {
		name     string
		meterIDs []uint8
		start    time.Time
		end      time.Time
		period   Period
		wantErr  error
	}{
		{
			name:    "empty meter IDs",
			start:   date("2025-01-01"),
			end:     date("2025-01-01"),
			period:  Daily,
			wantErr: ErrNoMeterIDs,
		},
		{
			name:     "reversed dates",
			meterIDs: []uint8{1},
			start:    date("2025-01-02"),
			end:      date("2025-01-01"),
			period:   Daily,
			wantErr:  ErrInvalidDateRange,
		},
		{
			name:     "unsupported period",
			meterIDs: []uint8{1},
			start:    date("2025-01-01"),
			end:      date("2025-01-01"),
			period:   "yearly",
			wantErr:  ErrInvalidPeriod,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
			_, err := New(repo).Generate(context.Background(), test.meterIDs, test.start, test.end, test.period)
			require.ErrorIs(t, err, test.wantErr)
			assert.Zero(t, repo.GetDailyEnergyConsumptionsBetweenDatesCallCount())
		})
	}
}

func TestGenerateReturnsRepositoryErrors(t *testing.T) {
	repositoryErr := errors.New("database unavailable")
	repo := new(repositoryfakes.FakeEnergyConsumptionRepositoryInterface)
	repo.GetDailyEnergyConsumptionsBetweenDatesReturns(nil, repositoryErr)

	_, err := New(repo).Generate(
		context.Background(),
		[]uint8{1},
		date("2025-01-01"),
		date("2025-01-01"),
		Daily,
	)

	require.ErrorIs(t, err, repositoryErr)
}

func date(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		panic(err)
	}
	return parsed
}
