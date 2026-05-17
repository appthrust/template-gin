package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"service": "gin", "databaseConfigured": os.Getenv("DATABASE_URL") != ""})
}

func main() {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/", status)
	router.GET("/healthz", status)
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
