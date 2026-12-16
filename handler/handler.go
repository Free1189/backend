package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateOpeningHadler(c *gin.Context) {
	c.JSON(	http.StatusOK, gin.H{
		"msg":"POST Openings",
	})
}
func ShowOpeningHadler(c *gin.Context) {
	c.JSON(	http.StatusOK, gin.H{
		"msg":"GET Openings",
	})
}
func DeleteOpeningHadler(c *gin.Context) {
	c.JSON(	http.StatusOK, gin.H{
		"msg":"DELETE Openings",
	})
}
func UpdateOpeningHadler(c *gin.Context) {
	c.JSON(	http.StatusOK, gin.H{
		"msg":"PUT Openings",
	})
}
func ListOpeningHadler(c *gin.Context) {
	c.JSON(	http.StatusOK, gin.H{
		"msg":"GET Openings",
	})
}
