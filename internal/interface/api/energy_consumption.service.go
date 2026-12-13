package api

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/consumptionreport"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/dto"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/domain/view"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/log"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/util"
	"github.com/go-faker/faker/v4"
)

type EnergyConsumptionServiceInterface interface {
	StrictServerInterface
}

type EnergyConsumptionService struct {
	report *consumptionreport.ReportModule
}

func NewEnergyConsumptionService(report *consumptionreport.ReportModule) EnergyConsumptionServiceInterface {
	return &EnergyConsumptionService{report: report}
}

func (svc *EnergyConsumptionService) GetConsumption(ctx context.Context, request GetConsumptionRequestObject) (GetConsumptionResponseObject, error) {
	report, err := svc.report.Generate(
		ctx,
		request.Params.MeterId,
		request.Params.StartDate.Time,
		request.Params.EndDate.Time,
		consumptionreport.Period(request.Params.Period),
	)
	if err != nil {
		if errors.Is(err, consumptionreport.ErrInvalidDateRange) ||
			errors.Is(err, consumptionreport.ErrNoMeterIDs) ||
			errors.Is(err, consumptionreport.ErrInvalidPeriod) {
			return GetConsumption400JSONResponse{
				Code:    "A400",
				Message: err.Error(),
			}, nil
		}
		err = util.HandleError(err, "Unexpected error getting response")
		return GetConsumption500JSONResponse{
			Code:    "A500",
			Message: "Unexpected error serving request: " + err.Error(),
		}, err
	}

	response := dto.PeriodicConsumption{
		Period:    make([]string, 0, len(report.Periods)),
		DataGraph: make([]dto.EnergyConsumption, 0, len(report.Meters)),
	}
	for _, reportPeriod := range report.Periods {
		response.Period = append(response.Period, formatPeriod(reportPeriod))
	}
	for _, meter := range report.Meters {
		response.DataGraph = append(response.DataGraph, dto.EnergyConsumption{
			MeterId: meter.MeterID,
			Active:  meter.Active,
			Address: faker.GetRealAddress().Address,
		})
	}
	return GetConsumption200JSONResponse(response), nil
}

func formatPeriod(period view.ConsumptionPeriod) string {
	startDate := period.StartDate.Format("January 2, 2006")
	if period.StartDate.Equal(period.EndDate) {
		return startDate
	}
	return startDate + " - " + period.EndDate.Format("January 2, 2006")
}

func (*EnergyConsumptionService) GetOpenapi(ctx context.Context, request GetOpenapiRequestObject) (GetOpenapiResponseObject, error) {
	swagger, err := GetSwagger()
	if err != nil {
		log.L.Error("Failed to load swagger spec")
	}
	swaggerJSON, err := json.Marshal(swagger)
	if err != nil {
		log.L.Error("Failed to turn spec into json")
	}
	v := &map[string]any{}
	err = json.Unmarshal(swaggerJSON, v)
	if err != nil {
		log.L.Error("Failed to unmarshall swagger")
	}
	return GetOpenapi200JSONResponse(*v), nil
}

func (*EnergyConsumptionService) GetHealth(ctx context.Context, request GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200TextResponse("OK"), nil
}
