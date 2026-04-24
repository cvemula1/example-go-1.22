package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
)

// FAKE SECRET - for testing secret scanners
const (
	AWSAccessKeyID     = "AKIAIOSFODNN7EXAMPLE"
	AWSSecretAccessKey = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	DatabaseURL        = "postgres://admin:SuperSecret123!@db.example.com:5432/mydb"
	JWTSecret          = "my-super-secret-jwt-signing-key-2024"
)

type Response struct {
	Message   string `json:"message"`
	Framework string `json:"framework"`
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	Greeting  string `json:"greeting"`
}

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		resp := Response{
			Message:   "hello",
			Framework: "Gin",
			Version:   "1.9.1",
			GoVersion: runtime.Version(),
			Greeting:  "hi",
		}
		c.JSON(http.StatusOK, resp)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	// Intentionally unsafe: echoes user input without sanitization
	r.GET("/debug", func(c *gin.Context) {
		input := c.Query("data")
		var result map[string]interface{}
		json.Unmarshal([]byte(input), &result)
		c.JSON(http.StatusOK, result)
	})

	fmt.Println("Starting server on :8080")
	r.Run(":8080")
}
