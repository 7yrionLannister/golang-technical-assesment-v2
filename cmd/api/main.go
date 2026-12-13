package main

import (
	"encoding/json"
	builtinlog "log"
	"net"
	"net/http"
	"os"

	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/consumptionreport"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/application/repository"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/interface/api"
	"github.com/7yrionLannister/golang-technical-assesment-v2/internal/interface/middleware"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/db"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/env"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/log"
)

func main() {
	// Load environment variables
	err := env.LoadEnv()
	if err != nil {
		builtinlog.Fatalf("Error loading environment variables: %v", err) // use log as our logger is not initialized yet
	}
	// Set the structured logger
	log.L.InitLogger(env.Env.LogLevel)

	// Migrate the database
	err = db.MigrateUp()
	if err != nil {
		log.L.Error("Error migrating database", "error", err)
		os.Exit(1)
	}
	log.L.Debug("Initialized application")

	// Start DB
	database, err := db.OpenDatabase()
	if err != nil {
		log.L.Error("Error initializing database connection", "error", err)
		os.Exit(1)
	}
	err = db.ImportTestData(database)
	if err != nil {
		log.L.Warn("Error importing test data", "error", err)
	}

	swagger, err := api.GetSwagger()
	if err != nil {
		log.L.Error("Failed to load swagger spec")
		os.Exit(1)
	}

	// Clear out the servers array in the swagger spec, that skips validating
	// that server names match. We don't know how this thing will be run.
	swagger.Servers = nil
	consumptionRepo := repository.NewEnergyConsumptionRepository(database)
	consumptionReport := consumptionreport.New(consumptionRepo)
	consumptionApi := api.NewEnergyConsumptionService(consumptionReport)
	strictServer := api.NewStrictHandlerWithOptions(consumptionApi, nil, api.StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			unexpectedResponse := api.GetConsumption500JSONResponse{
				Code:    "A501",
				Message: "Unexpected error",
			}
			w.Header().Add("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			body, _ := json.Marshal(unexpectedResponse)
			w.Write(body)
		},
	})

	r := http.NewServeMux()

	// set up middlewares
	validator := middleware.ValidatorMiddleware(swagger)
	logger := middleware.LoggingMiddleware(validator(r))

	// register our strictServer above as the handler for the interface
	api.HandlerFromMux(strictServer, r)

	s := &http.Server{
		Handler: logger,
		Addr:    net.JoinHostPort("0.0.0.0", env.Env.ServerPort),
	}

	log.L.Info("Server ready")
	builtinlog.Fatal(s.ListenAndServe())
}
