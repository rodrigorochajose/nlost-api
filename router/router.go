package router

import (
	"nlost-api/controller"

	"github.com/gin-gonic/gin"
)

func Init() {
	router := gin.Default()

	controller.InitController()

	initRoutes(router)

	router.Run()
}
