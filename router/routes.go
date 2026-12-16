package router

import (
	"github.com/Free1189/backend/handler"
	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	handler.InitializeHandler()
	v1 := router.Group("/api/v1")
	{
		//show opening
		v1.GET("/opening", handler.ShowOpeningHadler)
		v1.POST("/openings", handler.CreateOpeningHadler)
		v1.DELETE("/openings",handler.DeleteOpeningHadler)
		v1.PUT("/openings", handler.UpdateOpeningHadler)
		v1.GET("/openings", handler.ListOpeningHadler)

	}
}