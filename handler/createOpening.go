package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)


func CreateOpeningHadler(c *gin.Context) {
	request := CreateOpeningRequest{}
	
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "invalid:JSON"})
		return 

	}
	if err := request.Validate(); err != nil {
		logger.Errf("validation error : %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"err":err.Error()})
		return 
	}

	c.JSON(http.StatusCreated, request)
	
}