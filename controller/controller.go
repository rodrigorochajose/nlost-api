package controller

import (
	"nlost-api/config"
)

var (
	logger *config.Logger
)

func InitController() {
	logger = config.GetLogger("controller")
}
