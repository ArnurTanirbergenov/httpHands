package handler

import (
	"context"
	"fmt"
	"httphands/internal/database"
	"httphands/internal/handler"
	"httphands/internal/repository"
	"httphands/internal/usecase/subscriptionusecase"
	"log"
	"os"
)

func Start(ctx context.Context) error {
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

	db, err := database.NewPostgresDB(dbHost, dbPort, dbUser, dbPass, dbName)

	if err != nil {
		log.Fatal("Database connection not working: ", err.Error())
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("error closing db: %s", err)
		}
	}()
	repos := repository.NewRepository(db)

	subscriptionUseCase := subscriptionusecase.NewSubscriptionUseCase(repos.Subscription)

	handlers := handler.NewHandler(subscriptionUseCase)

	srv := handlers.InitRoutes()

	if err := srv.Run(":8080"); err != nil {
		return fmt.Errorf("server run failed: %w", err)
	}

	return nil
}
