package repository

import (
	"context"
	"time"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/view"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/log"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/util"
	"gorm.io/gorm"
)

//go:generate go tool counterfeiter . EnergyConsumptionRepositoryInterface
type EnergyConsumptionRepositoryInterface interface {
	GetDailyEnergyConsumptionsBetweenDates(ctx context.Context, meterIDs []uint8, startDate time.Time, endDate time.Time) ([]view.DailyEnergyConsumption, error)
}

type EnergyConsumptionRepository struct {
	db *gorm.DB
}

func NewEnergyConsumptionRepository(database *gorm.DB) EnergyConsumptionRepositoryInterface {
	return &EnergyConsumptionRepository{
		db: database,
	}
}

func (repo *EnergyConsumptionRepository) GetDailyEnergyConsumptionsBetweenDates(
	ctx context.Context,
	meterIDs []uint8,
	startDate time.Time,
	endDate time.Time,
) ([]view.DailyEnergyConsumption, error) {
	var result []view.DailyEnergyConsumption
	err := repo.db.WithContext(ctx).
		Table("energy_consumption").
		Select("device_id AS meter_id, DATE(created_at) AS date, SUM(consumption) AS total_consumption").
		Where("device_id IN ? AND created_at >= ? AND created_at < ?", meterIDs, startDate, endDate.AddDate(0, 0, 1)).
		Group("device_id, DATE(created_at)").
		Order("date, meter_id").
		Scan(&result).Error
	if err != nil {
		return nil, util.HandleError(err, "Failed to query energy consumptions")
	}
	log.L.Debug("query result", "daily_consumptions", result)
	return result, nil
}
