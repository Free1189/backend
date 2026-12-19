package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/Free1189/backend/schemas"
)


func ListOpeningHadler (c *gin.Context) {

	openings := []schemas.Opening{}
	if err := db.Find(&openings).Error; err != nil{
		logger.Errf("err: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error":"err listing"})
		return

	}
	

	c.JSON(http.StatusOK, gin.H{
		"message": "find",
		"list" : openings,
	})


}

