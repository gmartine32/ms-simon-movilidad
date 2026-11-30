package main

import (
	"context"
	"giandev/ms/infrastructure/db/postgres/drivers"
	"giandev/ms/infrastructure/db/postgres/migrations"
	"giandev/ms/presentation/boostrap"
	"giandev/ms/presentation/container"
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.SetOutput(os.Stdout)
	boostrap.UploadEnv()

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET environment variable must be set and at least 32 characters long")
	}

	dsn := os.Getenv("CONNECTION_POSTGRESQL")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	sqlDB, err := drivers.OpenSQLPostgres(ctx, drivers.SQLPostgresConfig{DSN: dsn})
	if err != nil {
		log.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer func() {
		_ = sqlDB.Close()
	}()

	if runMig, _ := strconv.ParseBool(os.Getenv("AUTO_MIGRATE")); runMig {
		if err := migrations.RunSQLMigrations(ctx, sqlDB); err != nil {
			log.Fatalf("failed to run SQL migrations: %v", err)
		}
	}

	ttlHours := 24
	if rawTTL := os.Getenv("JWT_TTL_HOURS"); rawTTL != "" {
		if parsed, parseErr := strconv.Atoi(rawTTL); parseErr == nil && parsed > 0 {
			ttlHours = parsed
		}
	}

	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "ms-simon-movilidad"
	}

	iotContainer := container.NewIoTContainer(sqlDB, []byte(jwtSecret), issuer, time.Duration(ttlHours)*time.Hour)
	boostrap.RunServer(iotContainer)
}
