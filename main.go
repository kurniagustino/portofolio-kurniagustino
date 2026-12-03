package main

import (
	"log"
	"os"
	"portfolio_kurnia/internal/app"
)

func main() {
	application := app.SetupApp(publicFS, staticFS)

	// Determine port for Vercel or local
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Starting server on port %s", port)
	if err := application.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
