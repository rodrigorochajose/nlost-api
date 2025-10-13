package router

import (
	"nlost-api/controller"

	"github.com/gin-gonic/gin"
)

func initRoutes(router *gin.Engine) {
	r := router.Group("/api")
	{
		r.GET("/items", controller.GetItems)

		r.GET("/item/:id", controller.GetItem)

		r.POST("/item", controller.CreateItem)

		r.PATCH("/item/:id", controller.UpdateItem)

		r.DELETE("/item/:id", controller.DeleteItem)

		r.GET("/export", controller.ExportItemsXML)

		r.POST("/import", controller.ImportItemsXML)
	}
}
