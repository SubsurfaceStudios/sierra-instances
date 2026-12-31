package routes

import (
	"net/http"
	"time"

	"github.com/SubsurfaceStudios/sierra-instances/responses"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getLiveliness(started time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, responses.OK(gin.H{
			"Uptime": time.Since(started),
		}))
	}
}

func getReadiness(maybeDB **gorm.DB, started time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		time.Sleep(3 * time.Second)

		if *maybeDB == nil {
			c.JSON(http.StatusServiceUnavailable, responses.Fail([]responses.ErrorInfo{
				{
					Code:    "no_database_connection",
					Message: "This service cannot currently access the database.",
				},
			}))
		} else {
			c.JSON(http.StatusOK, responses.OK(gin.H{
				"Uptime": time.Since(started),
			}))
		}
	}
}

func RegisterHealthRoutes(router *gin.Engine, maybeDB **gorm.DB) {
	now := time.Now()

	router.GET("/liveliness", getLiveliness(now))
	router.GET("/readiness", getReadiness(maybeDB, now))
}
