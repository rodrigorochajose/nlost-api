package controller

import (
	"net/http"
	"nlost-api/model"
	"nlost-api/service"
	"nlost-api/utils"

	"github.com/gin-gonic/gin"
)

func GetItems(c *gin.Context) {

	items, err := service.GetItems()

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, items)
}

func GetItem(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "GET Item By ID",
	})
}

func CreateItem(c *gin.Context) {
	request := utils.CreateItemRequest{}

	c.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.ErrorF("validation error: %v", err.Error())
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	item := model.Item{
		Image:         request.Image,
		Name:          request.Name,
		Description:   request.Description,
		Article:       request.Article,
		Plural:        request.Plural,
		ContainerSize: request.ContainerSize,
		DecayTo:       request.DecayTo,
		Duration:      request.Duration,
		Floorchange:   request.Floorchange,
		RotateTo:      request.RotateTo,
		SlotType:      request.SlotType,
		Type:          request.Type,
		WalkStack:     request.WalkStack,
		WeaponType:    request.WeaponType,
		Weight:        request.Weight,
		Worth:         request.Worth,
	}

	createdItem, err := service.CreateItem(item)

	if err != nil {
		logger.ErrorF("error creating item: %v", err)
		utils.SendError(c, http.StatusInternalServerError, "error creating item on database")
		return
	}

	utils.SendSuccess(c, "create-item", createdItem)
}

func UpdateItem(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Update Item",
	})
}

func DeleteItem(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "DELETE Item",
	})
}
