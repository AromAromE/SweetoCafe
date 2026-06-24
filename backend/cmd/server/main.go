package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Sweeto Cafe API running!"})
	})

	r.Run(":8080") //port 8080
}
