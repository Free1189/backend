package handler

import (
	"net/http"

	s "github.com/Free1189/backend/schemas"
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
	opening := s.Opening{
		Role: request.Role,
		Company: request.Company,
		Location: request.Location,
		Remote: *request.Remote,
		Link: request.Link,
		Salary: request.Salary,

	}
	if err := db.Create(&opening).Error; err != nil{
		logger.Errf("request opening error: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{"err":err.Error()})
		return
	}



	c.JSON ( http.StatusCreated, gin.H{
		"message": "opening create sucessful",
		"data": opening,
	})
	
}