package router

import (
	
	"github.com/gin-gonic/gin"
)

func Initialize() {
	// initialize router 
	router := gin.Default()
	
	//initialize Routers
	initializeRoutes(router)

	//run the server 
	router.Run(":8080")
}
