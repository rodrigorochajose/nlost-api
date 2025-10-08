package main

import (
	"nlost-api/config"
	"nlost-api/repository"
	"nlost-api/router"
)

var (
	log config.Logger
)

func main() {

	log = *config.GetLogger("main")

	err := config.Init()

	repository.InitRepository()

	if err != nil {
		log.ErrorF("Config Initialization error: %v", err)
		return
	}

	router.Init()
}
