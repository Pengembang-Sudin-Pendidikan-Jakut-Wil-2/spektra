package middleware

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"spektra-backend/pkg"

	"github.com/gin-gonic/gin"
)

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v\n%s", err, debug.Stack())

				pkg.InternalServerErrorResponse(c, "Internal server error", fmt.Sprintf("%v", err))
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
