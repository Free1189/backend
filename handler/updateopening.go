package handler

import (
	"net/http"

	"github.com/Free1189/backend/schemas"
	"github.com/gin-gonic/gin"
)

func UpdateOpeningHadler(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusNotFound, gin.H{
			"message":"id is required"})
			return
	}
	opening := schemas.Opening{}
	if err := db.First(&opening, "id = ?", id).Error; err != nil{
		logger.Errf("erro : %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"message": err.Error()})
		return 
	}
	request := UpdateOpeningRequest{}
	if err := c.ShouldBindJSON(&request); err != nil {
		logger.Errf("err: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "invalid update",
		})
		return
	}
	if err := request.Validate(); err != nil{
		logger.Errf("err : %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	if request.Role != "" {
		opening.Role = request.Role
	}
	if request.Company != "" {
		opening.Company = request.Company
	}
	if request.Location == ""{
		opening.Location = request.Location
	}
	if request.Remote != nil {
		opening.Remote = *request.Remote
	}
	if request.Link != "" {
		opening.Link = request.Link 
	}
	if request.Salary <= 0 {
		opening.Salary = request.Salary
	}

	if err := db.Save(&opening).Error; err != nil {
		logger.Errf("err: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "update is sucessful",
		"data": opening,
	})
}