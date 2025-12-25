package main

import (
	"log"
)

func main() {
	// Initialize app with dependency injection using Wire
	// Wire automatically handles all dependencies: Config -> DB -> Repository -> Service -> Controller -> Router
	// Returns AppResult containing both router and config to avoid loading config twice
	app, err := InitializeApp()
	if err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}

	// Start server using config from InitializeApp
	port := ":" + app.Config.Port
	if app.Config.Port == "" {
		port = ":8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := app.Router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
