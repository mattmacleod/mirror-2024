package api

import (
	"github.com/mattmacleod/mirror-2024/server/calendar"
	"github.com/mattmacleod/mirror-2024/server/westham"

	"github.com/gin-gonic/gin"
)

// AddRoutes will add the API routes to the supplied router. The calendar is
// optional, and its endpoint does not exist if it is nil.
func AddRoutes(router *gin.Engine, cal *calendar.Calendar, fixtures *westham.Fixtures) {

	// Basic versioning support.
	apiGroup := router.Group("/api/v1")

	// Add top-level endpoints
	apiGroup.GET("health", handleHealth)
	apiGroup.HEAD("health", handleHealthHead)

	apiGroup.GET("west-ham", handleWestHam(fixtures))
	if cal != nil {
		apiGroup.GET("calendar", handleCalendar(cal))
	}
}
