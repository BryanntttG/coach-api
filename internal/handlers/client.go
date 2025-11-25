package handlers

import (
	"database/sql" // Used for sql.NullString and sql.NullInt32 types
	"fmt"
	"net/http"
	"strconv" // Used to convert URL path param (string → int)

	"github.com/BryanntttG/coach-app-api/internal/db/sqlc" // SQLC-generated query methods
	"github.com/gin-gonic/gin"                             // Gin web framework
)

// CreateClientRequest represents the expected JSON body from the client.
// Gin uses the `binding` tags to validate fields.
type CreateClientRequest struct {
	Name              string `json:"name" binding:"required"`
	Email             string `json:"email" binding:"required,email"`
	Phone             string `json:"phone" binding:"required"`
	AssessmentNotes   string `json:"assessment_notes"`   // Optional field
	SessionsRemaining int    `json:"sessions_remaining"` // Optional, defaults to 0
}

// ClientHandler holds a reference to the SQLC store.
// All DB operations for clients go through this.
type ClientHandler struct {
	store *sqlc.Queries
}

// NewClientHandler is a constructor that receives SQLC's Queries struct
// and returns a handler with access to all DB methods.
func NewClientHandler(store *sqlc.Queries) *ClientHandler {
	return &ClientHandler{store: store}
}

// CreateClient handles POST /coaches/:coach_id/clients
// It inserts a new client under the given coach.
func (h *ClientHandler) CreateClient(c *gin.Context) {
	// Extract coach_id from URL
	coachIDParam := c.Param("coach_id")
	coachID, err := strconv.Atoi(coachIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach ID"})
		return
	}

	// ✅ Extract coach ID from JWT in context (stored as int32 in middleware)
	coachIDVal, ok := c.Get("coach_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing coach id in context"})
		return
	}

	coachIDFromToken, ok := coachIDVal.(int32)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid coach id type"})
		return
	}

	// ✅ Only allow logged-in coach to create THEIR OWN clients
	if int32(coachID) != coachIDFromToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	// Parse JSON body
	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, err := h.store.CreateClient(c, sqlc.CreateClientParams{
		CoachID: sql.NullInt32{
			Int32: int32(coachID),
			Valid: true,
		},
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
		AssessmentNotes: sql.NullString{
			String: req.AssessmentNotes,
			Valid:  req.AssessmentNotes != "",
		},
		SessionsRemaining: sql.NullInt32{
			Int32: int32(req.SessionsRemaining),
			Valid: true,
		},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":                 client.ID,
		"name":               client.Name,
		"email":              client.Email,
		"phone":              client.Phone,
		"assessment_notes":   client.AssessmentNotes.String,
		"sessions_remaining": client.SessionsRemaining.Int32,
	})
}

func (h *ClientHandler) GetClient(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client ID"})
		return
	}

	// ✅ 1. Extract coach_id from JWT stored in context (correctly)
	coachIDVal, ok := c.Get("coach_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing coach id in context"})
		return
	}

	coachIDFromToken, ok := coachIDVal.(int32)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid coach id type"})
		return
	}

	// 2. Load client from DB
	client, err := h.store.GetClientByID(c, int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	// 3. Authorization: coach must own the client
	if client.CoachID.Int32 != coachIDFromToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	// 4. Return the client
	c.JSON(http.StatusOK, client)
}

func (h *ClientHandler) UpdateClient(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client ID"})
		return
	}

	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// 1. Extract coach ID from JWT
	coachIDFromToken := c.GetInt("coach_id")

	// 2. Load existing client from DB
	existing, err := h.store.GetClientByID(c, int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	// 3. Authorization check — only the coach who owns this client may update
	if existing.CoachID.Int32 != int32(coachIDFromToken) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	params := sqlc.UpdateClientParams{
		ID:    int32(id),
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
		AssessmentNotes: sql.NullString{
			String: req.AssessmentNotes,
			Valid:  req.AssessmentNotes != "",
		},
		SessionsRemaining: sql.NullInt32{
			Int32: int32(req.SessionsRemaining),
			Valid: true,
		},
	}

	updated, err := h.store.UpdateClient(c, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *ClientHandler) DeleteClient(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client ID"})
		return
	}

	// 1. Extract coach_id from JWT
	coachIDFromToken := c.GetInt("coach_id")

	// 2. Load the existing client from DB
	existing, err := h.store.GetClientByID(c, int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	// 3. Authorization check: Only the owning coach can delete
	if existing.CoachID.Int32 != int32(coachIDFromToken) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	// 4. Delete client
	err = h.store.DeleteClient(c, int32(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "client deleted"})
}

// Get all clients for a specific coach
func (h *ClientHandler) ListClientsForCoach(c *gin.Context) {
	coachIDParam := c.Param("coach_id")
	coachID, err := strconv.Atoi(coachIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach ID"})
		return
	}

	// 1. Extract coach ID from JWT
	coachIDFromToken := c.GetInt("coach_id")

	// 2. Authorization:
	// A coach may only list THEIR OWN clients
	if int32(coachID) != int32(coachIDFromToken) {
		fmt.Println("coachIDFromToken =", coachIDFromToken, " coachIDFromURL =", coachID)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	// 3. Load clients for this coach
	clients, err := h.store.ListClientsForCoach(c, sql.NullInt32{
		Int32: int32(coachID),
		Valid: true,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 4. Return list
	c.JSON(http.StatusOK, clients)
}
