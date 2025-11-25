package handlers

import (
	"net/http"
	"strconv"

	"github.com/BryanntttG/coach-app-api/internal/db/sqlc"
	"github.com/BryanntttG/coach-app-api/internal/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterCoachRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginCoachRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateCoachRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type CoachHandler struct {
	store *sqlc.Queries
}

func NewCoachHandler(store *sqlc.Queries) *CoachHandler {
	return &CoachHandler{store: store}
}

// POST /coaches/register
func (h *CoachHandler) RegisterCoach(c *gin.Context) {

	var req RegisterCoachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	coach, err := h.store.CreateCoach(c, sqlc.CreateCoachParams{
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: string(hash),
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, coach)
}

// POST /coaches/login
func (h *CoachHandler) LoginCoach(c *gin.Context) {

	var req LoginCoachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	coach, err := h.store.GetCoachByEmail(c, req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(coach.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, err := utils.GenerateToken(coach.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"coach": coach,
	})
}

// GET /coach/:id
func (h *CoachHandler) GetCoach(c *gin.Context) {

	urlID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok || int32(urlID) != tokenID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	coach, err := h.store.GetCoachByID(c, int32(urlID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "coach not found"})
		return
	}

	c.JSON(http.StatusOK, coach)
}

// PUT /coach/:id
func (h *CoachHandler) UpdateCoach(c *gin.Context) {

	urlID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok || tokenID != int32(urlID) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	var req UpdateCoachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.store.UpdateCoach(c, sqlc.UpdateCoachParams{
		ID:    int32(urlID),
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DELETE /coach/:id
func (h *CoachHandler) DeleteCoach(c *gin.Context) {

	urlID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid coach id"})
		return
	}

	tokenID, ok := getCoachIDFromContext(c)
	if !ok || tokenID != int32(urlID) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not allowed"})
		return
	}

	err = h.store.DeleteCoach(c, int32(urlID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "coach deleted"})
}
