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

	// Protected routes
	auth := router.Group("/")
	auth.Use(middleware.AuthMiddleware())

	// ---------------------
	// CLIENT ROUTES
	// ---------------------
	auth.POST("/coaches/:coach_id/clients", clientHandler.CreateClient)
	auth.GET("/coaches/:coach_id/clients", clientHandler.ListClientsForCoach)
	auth.GET("/clients/:client_id", clientHandler.GetClient)
	auth.PUT("/clients/:client_id", clientHandler.UpdateClient)
	auth.DELETE("/clients/:client_id", clientHandler.DeleteClient)

	// ---------------------
	// COACH ROUTES
	// ---------------------
	auth.GET("/coach/:id", coachHandler.GetCoach)
	auth.PUT("/coach/:id", coachHandler.UpdateCoach)
	auth.DELETE("/coach/:id", coachHandler.DeleteCoach)

	// SESSION ROUTES

	// Create session for a specific client
	auth.POST("/clients/:client_id/sessions", sessionHandler.CreateSession)

	// List all sessions for a specific client
	auth.GET("/clients/:client_id/sessions", sessionHandler.ListSessionsForClient)

	// List all sessions for a specific coach
	auth.GET("/coaches/:coach_id/sessions", sessionHandler.ListSessionsForCoach)

	// Get a single session
	auth.GET("/sessions/:id", sessionHandler.GetSession)

	// Cancel a session
	auth.PUT("/sessions/:id/cancel", sessionHandler.CancelSession)

}
