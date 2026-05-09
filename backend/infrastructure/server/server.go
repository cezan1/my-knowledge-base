package server

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func NewServer() *gin.Engine {
	r := gin.Default()

	r.MaxMultipartMemory = 8 << 20

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowedOrigins := getAllowedOrigins()

		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
				c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
				c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
				break
			}
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	return r
}

func getAllowedOrigins() []string {
	defaultOrigins := []string{
		"http://localhost:5173",
		"http://localhost:5174",
		"http://127.0.0.1:5173",
		"http://127.0.0.1:5174",
	}

	envOrigins := os.Getenv("ALLOWED_ORIGINS")
	if envOrigins != "" {
		parsed := strings.Split(envOrigins, ",")
		for _, o := range parsed {
			trimmed := strings.TrimSpace(o)
			if trimmed != "" {
				defaultOrigins = append(defaultOrigins, trimmed)
			}
		}
	}

	return defaultOrigins
}

func GetPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}

func RegisterHealthRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Knowledge Base API is running",
		})
	})
}

func Start(r *gin.Engine) {
	port := GetPort()
	log.Printf("Server starting on port %s...", port)
	log.Fatal(r.Run(":" + port))
}

func StartWithAddress(addr string) {
	log.Printf("Server starting on %s...", addr)
	if err := gin.New().Run(addr); err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}