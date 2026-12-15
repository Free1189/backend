package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		//show opening
		v1.GET("/openings", func(c *gin.Context){c.JSON(http.StatusOK, gin.H{"msg":"GET Openings"})})
		v1.POST("/openings", func(c *gin.Context){c.JSON(http.StatusOK, gin.H{"msg":"POST Openings"})})
		v1.DELETE("/openings", func(c *gin.Context){c.JSON(http.StatusOK, gin.H{"msg":"DELETE Openings"})})
		v1.PUT("/openings", func(c *gin.Context){c.JSON(http.StatusOK, gin.H{"msg":"PUT Openings"})})
	}
}