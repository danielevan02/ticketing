package main

import (
	"log"

	"ticketing-api/internal/config"
	"ticketing-api/internal/platform/database"
	"ticketing-api/internal/router"
	"ticketing-api/internal/ticket"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostGres(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(&ticket.Ticket{}); err != nil {
		log.Fatalf("failed migrate database: %v", err)
	}

	ticketRepo := ticket.NewRepository(db)
	ticketService := ticket.NewService(ticketRepo)
	ticketHandler := ticket.NewHandler(ticketService)

	r := router.New(ticketHandler)

	log.Printf("Server running on http://localhost:%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}