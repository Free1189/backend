package handler

import (
	"net/http"

	"github.com/Free1189/backend/schemas"
	"github.com/gin-gonic/gin"
)

func DeleteOpeningHadler(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message":"id invalid"})
			return
	}
	opening := schemas.Opening{}

	if err := db.First(&opening, "id = ?", id).Error; err != nil{ 
		logger.Errf("erro : %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"message": "opening not found"})
		return
	}

	if err := db.Delete(&opening).Error; err != nil {
		logger.Errf("Cant delet opening: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error()})
		return 
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "opening deleted",
		"data": opening,
	})


}