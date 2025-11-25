package handlers

import (
	"database/sql"
	"fmt"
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

// -------------------------------
// Create a session (coach books it)
// POST /clients/:client_id/sessions
// -------------------------------
func (h *SessionHandler) CreateSession(c *gin.Context) {

	// 1. Coach ID from JWT (set by AuthMiddleware)
	coachVal, _ := c.Get("coach_id")
	coachIDFromToken := coachVal.(int)

	// 2. Client ID from URL
	clientIDParam := c.Param("client_id")
	clientID, err := strconv.Atoi(clientIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client ID"})
		return
	}

	// 3. Load client and ensure coach owns them
	client, err := h.store.GetClientByID(c, int32(clientID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		return
	}
	fmt.Println("DEBUG CLIENT FROM DB: id =", client.ID,
		"coach_id =", client.CoachID.Int32,
		"valid =", client.CoachID.Valid)

	if !client.CoachID.Valid || client.CoachID.Int32 != int32(coachIDFromToken) {
		fmt.Println("Route param client_id =", c.Param("client_id"))

		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	// 4. Parse times
	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ...

	// Optional DEBUG: see exactly what IDs we are using
	fmt.Printf(
		"DEBUG CreateSession: clientID=%d (db=%d) coachIDFromToken=%d coachIDFromClient=%d\n",
		clientID,
		client.ID,
		coachIDFromToken,
		client.CoachID.Int32,
	)

	// 5. Prevent overlapping bookings for this coach
	overlaps, err := h.store.CheckSessionOverlap(
		c,
		sqlc.CheckSessionOverlapParams{
			CoachID: sql.NullInt32{
				Int32: client.CoachID.Int32, // use the coach_id from the client row
				Valid: true,
			},
			StartTime: req.StartTime,
			EndTime:   req.EndTime,
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check overlap"})
		return
	}
	if len(overlaps) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session time overlaps with an existing booking"})
		return
	}

	// 6. Actually create the session
	session, err := h.store.CreateSession(
		c,
		sqlc.CreateSessionParams{
			ClientID: sql.NullInt32{
				Int32: client.ID, // use client.ID from DB
				Valid: true,
			},
			CoachID: sql.NullInt32{
				Int32: client.CoachID.Int32, // use coach_id from DB
				Valid: true,
			},
			StartTime: req.StartTime,
			EndTime:   req.EndTime,
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to create session: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, session)
}

// ----------------------------
// Get session by ID
// GET /sessions/:id
// ----------------------------
func (h *SessionHandler) GetSession(c *gin.Context) {
	sessionIDParam := c.Param("id")
	sessionID, err := strconv.Atoi(sessionIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session ID"})
		return
	}

	session, err := h.store.GetSessionByID(c, int32(sessionID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	coachID := c.GetInt("coach_id")

	// Only coach who owns the session may view it
	if !session.CoachID.Valid || session.CoachID.Int32 != int32(coachID) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	c.JSON(http.StatusOK, session)
}

// ------------------------------------
// List sessions for a coach
// GET /coaches/:coach_id/sessions
// ------------------------------------
func (h *SessionHandler) ListSessionsForCoach(c *gin.Context) {
	coachID := c.GetInt("coach_id")
	urlCoachID, _ := strconv.Atoi(c.Param("coach_id"))

	// Must match JWT
	if coachID != urlCoachID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	sessions, err := h.store.ListSessionsForCoach(c,
		sql.NullInt32{Int32: int32(coachID), Valid: true},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch sessions"})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// ------------------------------------
// List sessions for a client
// GET /clients/:client_id/sessions
// ------------------------------------
func (h *SessionHandler) ListSessionsForClient(c *gin.Context) {
	clientIDParam := c.Param("client_id")
	clientID, err := strconv.Atoi(clientIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client ID"})
		return
	}

	coachID := c.GetInt("coach_id")

	// Confirm that the client belongs to this coach
	client, err := h.store.GetClientByID(c, int32(clientID))
	if err != nil || client.CoachID.Int32 != int32(coachID) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	sessions, err := h.store.ListSessionsForClient(c,
		sql.NullInt32{Int32: int32(clientID), Valid: true},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch sessions"})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// --------------------------------------------
// Cancel session
// PUT /sessions/:id/cancel
// Rules:
// - Coach can always cancel
// - Client cannot cancel within 24 hours of start_time
// --------------------------------------------
func (h *SessionHandler) CancelSession(c *gin.Context) {
	sessionIDParam := c.Param("id")
	sessionID, err := strconv.Atoi(sessionIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session ID"})
		return
	}

	session, err := h.store.GetSessionByID(c, int32(sessionID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	coachID := c.GetInt("coach_id")

	// If coach is canceling → always allowed
	if session.CoachID.Valid && session.CoachID.Int32 == int32(coachID) {
		updated, _ := h.store.CancelSession(c, int32(sessionID))
		c.JSON(http.StatusOK, updated)
		return
	}

	// If client canceling → enforce 24 hour rule
	now := time.Now()
	if session.StartTime.Sub(now) < 24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot cancel within 24 hours of session"})
		return
	}

	updated, err := h.store.CancelSession(c, int32(sessionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to cancel session"})
		return
	}

	c.JSON(http.StatusOK, updated)
}
