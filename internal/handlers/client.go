package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/BryanntttG/coach-app-api/internal/db/sqlc"
	"github.com/gin-gonic/gin"
)

// ─────────────────────────────────────────────
// Request struct
// ─────────────────────────────────────────────
type CreateClientRequest struct {
	Name              string `json:"name" binding:"required"`
	Email             string `json:"email" binding:"required,email"`
	Phone             string `json:"phone" binding:"required"`
	AssessmentNotes   string `json:"assessment_notes"`
	SessionsRemaining int    `json:"sessions_remaining"`
}

type ClientHandler struct {
	store *sqlc.Queries
}

func NewClientHandler(store *sqlc.Queries) *ClientHandler {
	return &ClientHandler{store: store}
}

// ─────────────────────────────────────────────
// POST /coaches/:coach_id/clients
// ─────────────────────────────────────────────
func (h *ClientHandler) CreateClient(c *gin.Context) {

	urlID, err := strconv.Atoi(c.Param("coach_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok || tokenID != int32(urlID) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, err := h.store.CreateClient(c, sqlc.CreateClientParams{
		CoachID: sql.NullInt32{Int32: tokenID, Valid: true},
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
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

	c.JSON(http.StatusCreated, client)
}

// ─────────────────────────────────────────────
// GET /clients/:client_id
// ─────────────────────────────────────────────
func (h *ClientHandler) GetClient(c *gin.Context) {

	clientID, err := strconv.Atoi(c.Param("client_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	client, err := h.store.GetClientByID(c, int32(clientID))
	if err != nil || !client.CoachID.Valid {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	if client.CoachID.Int32 != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	c.JSON(http.StatusOK, client)
}

// ─────────────────────────────────────────────
// GET /coaches/:coach_id/clients
// ─────────────────────────────────────────────
func (h *ClientHandler) ListClientsForCoach(c *gin.Context) {

	urlID, err := strconv.Atoi(c.Param("coach_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok || tokenID != int32(urlID) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	clients, err := h.store.ListClientsForCoach(c, sql.NullInt32{
		Int32: tokenID,
		Valid: true,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clients)
}

// ─────────────────────────────────────────────
// PUT /clients/:client_id
// ─────────────────────────────────────────────
func (h *ClientHandler) UpdateClient(c *gin.Context) {

	clientID, err := strconv.Atoi(c.Param("client_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	existing, err := h.store.GetClientByID(c, int32(clientID))
	if err != nil || !existing.CoachID.Valid {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	if existing.CoachID.Int32 != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.store.UpdateClient(c, sqlc.UpdateClientParams{
		ID:    int32(clientID),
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

	c.JSON(http.StatusOK, updated)
}

// ─────────────────────────────────────────────
// DELETE /clients/:client_id
// ─────────────────────────────────────────────
func (h *ClientHandler) DeleteClient(c *gin.Context) {

	clientID, err := strconv.Atoi(c.Param("client_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	client, err := h.store.GetClientByID(c, int32(clientID))
	if err != nil || !client.CoachID.Valid {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}

	if client.CoachID.Int32 != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	err = h.store.DeleteClient(c, int32(clientID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "client deleted"})
}
