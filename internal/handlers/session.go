package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/BryanntttG/coach-app-api/internal/db/sqlc"
	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	store *sqlc.Queries
}

type CreateSessionRequest struct {
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required"`
}

func NewSessionHandler(store *sqlc.Queries) *SessionHandler {
	return &SessionHandler{store: store}
}

// POST /clients/:client_id/sessions
func (h *SessionHandler) CreateSession(c *gin.Context) {

	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	clientID, err := strconv.Atoi(c.Param("client_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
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

	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	overlaps, err := h.store.CheckSessionOverlap(c, sqlc.CheckSessionOverlapParams{
		CoachID:   sql.NullInt32{Int32: tokenID, Valid: true},
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed checking overlap"})
		return
	}
	if len(overlaps) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session overlaps"})
		return
	}

	session, err := h.store.CreateSession(c, sqlc.CreateSessionParams{
		ClientID:  sql.NullInt32{Int32: client.ID, Valid: true},
		CoachID:   sql.NullInt32{Int32: tokenID, Valid: true},
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create session"})
		return
	}

	c.JSON(http.StatusCreated, session)
}

// GET /clients/:client_id/sessions
func (h *SessionHandler) ListSessionsForClient(c *gin.Context) {
	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	clientID, err := strconv.Atoi(c.Param("client_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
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

	sessions, err := h.store.ListSessionsForClient(c, sql.NullInt32{
		Int32: int32(clientID),
		Valid: true,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch sessions"})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// GET /coaches/:coach_id/sessions
func (h *SessionHandler) ListSessionsForCoach(c *gin.Context) {
	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	urlID, err := strconv.Atoi(c.Param("coach_id"))
	if err != nil || int32(urlID) != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	sessions, err := h.store.ListSessionsForCoach(c, sql.NullInt32{
		Int32: tokenID,
		Valid: true,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch sessions"})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// GET /sessions/:id
func (h *SessionHandler) GetSession(c *gin.Context) {
	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	sessionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session id"})
		return
	}

	session, err := h.store.GetSessionByID(c, int32(sessionID))
	if err != nil || !session.CoachID.Valid {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if session.CoachID.Int32 != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	c.JSON(http.StatusOK, session)
}

// PUT /sessions/:id/cancel
func (h *SessionHandler) CancelSession(c *gin.Context) {
	tokenID, ok := getCoachIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	sessionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session id"})
		return
	}

	session, err := h.store.GetSessionByID(c, int32(sessionID))
	if err != nil || !session.CoachID.Valid {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if session.CoachID.Int32 != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	updated, err := h.store.CancelSession(c, int32(sessionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to cancel session"})
		return
	}

	c.JSON(http.StatusOK, updated)
}
