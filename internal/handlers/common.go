package handlers

import "github.com/gin-gonic/gin"

func getCoachIDFromContext(c *gin.Context) (int32, bool) {
	val, ok := c.Get("coach_id")
	if !ok {
		return 0, false
	}
	id, ok := val.(int32)
	return id, ok
}
