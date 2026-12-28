package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mattmacleod/mirror-2024/server/westham"
)

func handleWestHam(fixtures *westham.Fixtures) gin.HandlerFunc {
	return func(c *gin.Context) {
		match, err := fixtures.Next(time.Now())
		if err != nil {
			c.JSON(http.StatusBadGateway, map[string]interface{}{"Error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, map[string]interface{}{"nextHomeMatch": match})
	}
}
