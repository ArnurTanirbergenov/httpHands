package main

import (
	"context"
	"log"

	app "httphands/internal/app"
)

// @title           Subscription API
// @version         1.0
// @description     API Server for Subscription Management Application

// @host      localhost:8080
// @BasePath  /api/v1
func main() {
	if err := app.Start(context.Background()); err != nil {
		log.Fatalf("Service fatal error: %s", err)
	}
}
