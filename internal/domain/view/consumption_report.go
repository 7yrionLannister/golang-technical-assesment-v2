package view

import "time"

type DailyEnergyConsumption struct {
	MeterID          uint8
	Date             time.Time
	TotalConsumption float32
}

type ConsumptionPeriod struct {
	StartDate time.Time
	EndDate   time.Time
}

type MeterConsumption struct {
	MeterID uint8
	Active  []float32
}

type ConsumptionReport struct {
	Periods []ConsumptionPeriod
	Meters  []MeterConsumption
}
