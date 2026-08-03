package main

import (
	"log"
	"os"

	"github.com/conceicaoG/fintrack-bfa/internal/despesas"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

// main é o ponto de entrada do aplicativo FinTrack BFA.
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Arquivo .env não encontrado, usando variáveis do ambiente")
	}

	fintrackAPIURL := os.Getenv("FINTRACK_API_URL")
	if fintrackAPIURL == "" {
		fintrackAPIURL = "http://localhost:3000"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	client := despesas.NewFinTrackClient(fintrackAPIURL)
	service := despesas.NewService(client)
	handler := despesas.NewHandler(service)

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"servico": "fintrack-bfa",
		})
	})

	app.Post("/despesas", handler.CriarDespesa)

	log.Printf("FinTrack BFA iniciado na porta %s", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Erro ao iniciar BFA:", err)
	}
}
