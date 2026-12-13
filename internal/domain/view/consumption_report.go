package view

import "time"

type DailyEnergyConsumption struct {
	MeterID          int
	Date             time.Time
	TotalConsumption float32
}

type ConsumptionPeriod struct {
	StartDate time.Time
	EndDate   time.Time
}

type MeterConsumption struct {
	MeterID int
	Active  []float32
}

type ConsumptionReport struct {
	Periods []ConsumptionPeriod
	Meters  []MeterConsumption
}
