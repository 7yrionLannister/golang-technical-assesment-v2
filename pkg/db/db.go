package db

import (
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/env"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/log"
	"github.com/7yrionLannister/golang-technical-assesment-v2/pkg/util"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var gormConfig = &gorm.Config{
	NamingStrategy: schema.NamingStrategy{
		SingularTable: true,
	},
	Logger: logger.Default.LogMode(logger.Silent),
}

func OpenDatabase() (*gorm.DB, error) {
	// Connect gorm to database
	log.L.Debug("Connecting to database at " + env.Env.DataBaseUrl)
	database, err := gorm.Open(postgres.New(postgres.Config{
		DriverName: "pgx",
		DSN:        env.Env.DataBaseUrl,
	}), gormConfig)
	if err != nil {
		return nil, util.HandleError(err, "Failed to connect to database")
	}
	log.L.Debug("Connected to database")
	return database, nil
}
