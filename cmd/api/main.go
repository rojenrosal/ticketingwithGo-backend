package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rojenrosal/ticketingwithGo-v1/handlers"
	"github.com/rojenrosal/ticketingwithGo-v1/repositories"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName:      "goticketing",
		ServerHeader: "Fiber",
	})

	// repositories
	eventRepository := repositories.NewEventRepository(nil)

	// routing
	server := app.Group("/api")

	// handlers
	handlers.NewEventHandler(server.Group("/event"), eventRepository)

	app.Listen(":3000")
}
