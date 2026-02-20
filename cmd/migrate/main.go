package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please give a migration direction: up or down")
	}
	direction := os.Args[1]
	getEnv := func(key, defaultValue string) string {
		if value := os.Getenv(key); value != "" {
			return value
		}
		return defaultValue
	}

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASSWORD", "dead123")
	dbName := getEnv("DB_NAME", "subscription_db")

	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)

	m, err := migrate.New(
		"file://migration",
		databaseURL,
	)

	if err != nil {
		log.Fatal("Error migrate init: ", err)
	}

	switch direction {
	case "up":
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("No new UP migration")
			} else {
				log.Fatal("Up migrations error: ", err)
			}
		} else {
			fmt.Println("All good, UP migration done")
		}
	case "down":
		if err := m.Down(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("No new DOWN migration")
			} else {
				log.Fatal("Down migrations error: ", err)
			}
		} else {
			fmt.Println("All good, DOWN migration done")
		}
	}

}
