package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/metrics", func(c *gin.Context) {
		var data map[string]interface{}
		c.BindJSON(&data)

		// TODO: push naar Redis / VictoriaMetrics
		c.JSON(200, gin.H{"received": true})
	})

	r.Run(":8080")
}
