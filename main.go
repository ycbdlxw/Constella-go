package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"mymodule/db"
	"mymodule/internal/config"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Mock DB
	db := db.NewMockDB()

	// Create Gin engine and set up routes
	r := gin.Default()

	r.GET("/metadata/table/:tableName", func(c *gin.Context) {
		tableName := c.Param("tableName")
		table, err := db.GetTable(c.Request.Context(), tableName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if table == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Table not found"})
			return
		}

		c.JSON(http.StatusOK, table)
	})

	// Start server
	r.Run(cfg.Server.Port)
}
