package routes

import (
	"github.com/BryanntttG/coach-app-api/internal/db/sqlc"
	"github.com/BryanntttG/coach-app-api/internal/handlers"
	"github.com/BryanntttG/coach-app-api/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, store *sqlc.Queries) {

	coachHandler := handlers.NewCoachHandler(store)
	clientHandler := handlers.NewClientHandler(store)
	sessionHandler := handlers.NewSessionHandler(store)

	// Public routes
	router.POST("/coaches/register", coachHandler.RegisterCoach)
	router.POST("/coaches/login", coachHandler.LoginCoach)

	// Protected
	auth := router.Group("/")
	auth.Use(middleware.AuthMiddleware())

	// Clients
	auth.POST("/coaches/:coach_id/clients", clientHandler.CreateClient)
	auth.GET("/coaches/:coach_id/clients", clientHandler.ListClientsForCoach)
	auth.GET("/clients/:client_id", clientHandler.GetClient)
	auth.PUT("/clients/:client_id", clientHandler.UpdateClient)
	auth.DELETE("/clients/:client_id", clientHandler.DeleteClient)

	// Coaches
	auth.GET("/coach/:id", coachHandler.GetCoach)
	auth.PUT("/coach/:id", coachHandler.UpdateCoach)
	auth.DELETE("/coach/:id", coachHandler.DeleteCoach)

	// Sessions
	auth.POST("/clients/:client_id/sessions", sessionHandler.CreateSession)
	auth.GET("/clients/:client_id/sessions", sessionHandler.ListSessionsForClient)
	auth.GET("/coaches/:coach_id/sessions", sessionHandler.ListSessionsForCoach)
	auth.GET("/sessions/:id", sessionHandler.GetSession)
	auth.PUT("/sessions/:id/cancel", sessionHandler.CancelSession)
}
