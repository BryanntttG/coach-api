package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/BryanntttG/coach-app-api/internal/db"
	"github.com/BryanntttG/coach-app-api/internal/routes"
)

func main() {
	godotenv.Load()
	// Load env
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	// Connect DB
	sqlDB := db.ConnectDB(host, port, user, pass, name)
	store := db.NewStore(sqlDB)

	// Create router
	router := gin.Default()

	// Register routes
	routes.RegisterRoutes(router, store)

	// Start server
	router.Run(":8080")
}
