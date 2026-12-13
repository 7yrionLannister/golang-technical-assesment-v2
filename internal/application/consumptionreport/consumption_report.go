package consumptionreport

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/repository"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/view"
)

type Period string

const (
	Daily   Period = "daily"
	Weekly  Period = "weekly"
	Monthly Period = "monthly"
)

var (
	ErrInvalidDateRange = errors.New("start date must be on or before end date")
	ErrNoMeterIDs       = errors.New("at least one meter ID is required")
	ErrInvalidPeriod    = errors.New("unsupported consumption period")
)

type ReportModule struct {
	repo repository.EnergyConsumptionRepositoryInterface
}

func New(repo repository.EnergyConsumptionRepositoryInterface) *ReportModule {
	return &ReportModule{repo: repo}
}

func (module *ReportModule) Generate(
	ctx context.Context,
	meterIDs []uint8,
	startDate time.Time,
	endDate time.Time,
	period Period,
) (view.ConsumptionReport, error) {
	if len(meterIDs) == 0 {
		return view.ConsumptionReport{}, ErrNoMeterIDs
	}

	startDate = utcDate(startDate)
	endDate = utcDate(endDate)
	if endDate.Before(startDate) {
		return view.ConsumptionReport{}, ErrInvalidDateRange
	}

	if period != Daily && period != Weekly && period != Monthly {
		return view.ConsumptionReport{}, fmt.Errorf("%w: %q", ErrInvalidPeriod, period)
	}

	orderedMeterIDs := uniqueMeterIDs(meterIDs)
	dailyConsumptions, err := module.repo.GetDailyEnergyConsumptionsBetweenDates(
		ctx,
		orderedMeterIDs,
		startDate,
		endDate,
	)
	if err != nil {
		return view.ConsumptionReport{}, err
	}

	periods := buildPeriods(startDate, endDate, period)
	consumptionByMeterAndDate := make(map[uint8]map[time.Time]float32, len(orderedMeterIDs))
	for _, dailyConsumption := range dailyConsumptions {
		date := utcDate(dailyConsumption.Date)
		if _, ok := consumptionByMeterAndDate[dailyConsumption.MeterID]; !ok {
			consumptionByMeterAndDate[dailyConsumption.MeterID] = make(map[time.Time]float32)
		}
		consumptionByMeterAndDate[dailyConsumption.MeterID][date] += dailyConsumption.TotalConsumption
	}

	report := view.ConsumptionReport{
		Periods: periods,
		Meters:  make([]view.MeterConsumption, 0, len(orderedMeterIDs)),
	}
	for _, meterID := range orderedMeterIDs {
		meterConsumption := view.MeterConsumption{
			MeterID: meterID,
			Active:  make([]float32, 0, len(periods)),
		}
		for _, reportPeriod := range periods {
			var total float32
			for date := reportPeriod.StartDate; !date.After(reportPeriod.EndDate); date = date.AddDate(0, 0, 1) {
				total += consumptionByMeterAndDate[meterID][date]
			}
			meterConsumption.Active = append(meterConsumption.Active, total)
		}
		report.Meters = append(report.Meters, meterConsumption)
	}

	return report, nil
}

func uniqueMeterIDs(meterIDs []uint8) []uint8 {
	seen := make(map[uint8]struct{}, len(meterIDs))
	uniqueIDs := make([]uint8, 0, len(meterIDs))
	for _, meterID := range meterIDs {
		if _, exists := seen[meterID]; exists {
			continue
		}
		seen[meterID] = struct{}{}
		uniqueIDs = append(uniqueIDs, meterID)
	}
	return uniqueIDs
}

func buildPeriods(startDate time.Time, endDate time.Time, period Period) []view.ConsumptionPeriod {
	periods := make([]view.ConsumptionPeriod, 0)
	// Keep clamped month boundaries anchored to the original start date.
	monthOffset := 1
	for periodStart := startDate; !periodStart.After(endDate); {
		var nextStart time.Time
		switch period {
		case Daily:
			nextStart = periodStart.AddDate(0, 0, 1)
		case Weekly:
			nextStart = periodStart.AddDate(0, 0, 7)
		case Monthly:
			nextStart = addMonthsClamped(startDate, monthOffset)
			monthOffset++
		}

		periodEnd := nextStart.AddDate(0, 0, -1)
		if nextStart.After(endDate) {
			periodEnd = endDate
		}
		periods = append(periods, view.ConsumptionPeriod{
			StartDate: periodStart,
			EndDate:   periodEnd,
		})
		periodStart = nextStart
	}
	return periods
}

func addMonthsClamped(anchor time.Time, months int) time.Time {
	targetMonth := time.Date(anchor.Year(), anchor.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := targetMonth.AddDate(0, 1, -1).Day()
	day := anchor.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(targetMonth.Year(), targetMonth.Month(), day, 0, 0, 0, 0, time.UTC)
}

func utcDate(date time.Time) time.Time {
	date = date.UTC()
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
