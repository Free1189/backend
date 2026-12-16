package main

import (
	
	"github.com/Free1189/backend/config"
	"github.com/Free1189/backend/router"
)

var (
	logger config.Logger

)

func main() {
	logger = *config.NewLogger("main")

	err := config.Init()
	if err != nil {
		logger.Errf("config inicialization error: %s", err)
		return
	}

	
	router.Initialize()


}
