package main

import (
	"fmt"
	"log"
	"net/http"
	"searchservice/handlers"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		log.Printf("[SearchService] %s %s | Status: %d | Duration: %v",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration,
		)
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[SearchService] PANIC recovered: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}

func main() {
	r := gin.New()
	r.Use(RecoveryMiddleware())
	r.Use(LoggingMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "search-service",
			"status":  "ok",
		})
	})

	r.GET("/search", handlers.SearchNotes)

	port := ":9090"
	fmt.Printf("SearchService running on %s\n", port)
	r.Run(port)
}
