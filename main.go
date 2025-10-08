package main

import (
	"log"
	"os"
	"github.com/joho/godotenv"
	"praktikum5/config"
	"praktikum5/database"
	"praktikum5/route"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }
	// Memuat variabel lingkungan
	config.LoadEnv()

	// Terhubung ke database
	database.ConnectDB()

	// Membuat instance aplikasi Fiber baru
	app := fiber.New()
	app.Use(logger.New())

	// Tambahkan route untuk root agar tidak 404
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to Alumni API")
	})

	// Mengatur rute (routes)
	route.SetupRoutes(app, database.DB)

	// Memulai server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}
	log.Fatal(app.Listen(":" + port))
}