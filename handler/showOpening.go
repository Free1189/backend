package handler

import (
	"net/http"

	"github.com/Free1189/backend/schemas"
	"github.com/gin-gonic/gin"
)
func ShowOpeningHadler(c *gin.Context) {
	id := c.Query("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "id is required"})
		return
	}

	opening := schemas.Opening{}

	if err := db.First(&opening, "id = ?", id).Error; err != nil{
		logger.Errf("err: %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"message": err.Error(),
		})
		return
	} 


	c.JSON(	http.StatusOK, gin.H{
		"message": "opening found and show",
		"data": opening,
	})
}