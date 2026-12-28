package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mattmacleod/mirror-2024/server/calendar"
)

func handleCalendar(cal *calendar.Calendar) gin.HandlerFunc {
	return func(c *gin.Context) {
		// The events are private, so don't let other websites read them.
		c.Writer.Header().Del("Access-Control-Allow-Origin")
		c.Writer.Header().Set("Cache-Control", "no-store")

		upcoming, err := cal.Upcoming(time.Now())
		if err != nil {
			c.JSON(http.StatusBadGateway, map[string]interface{}{"Error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, upcoming)
	}
}
