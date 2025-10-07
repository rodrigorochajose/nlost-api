package main

import (
	"nlost-api/config"
	"nlost-api/router"
	"nlost-api/service"
)

var (
	log config.Logger
)

func main() {

	log = *config.GetLogger("main")

	err := config.Init()

	service.InitService()

	if err != nil {
		log.ErrorF("Config Initialization error: %v", err)
		return
	}

	router.Init()
}
