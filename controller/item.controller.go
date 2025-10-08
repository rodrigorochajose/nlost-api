package controller

import (
	"net/http"
	"nlost-api/model"
	"nlost-api/service"
	"nlost-api/utils"
	"strconv"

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
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	item, err := service.GetItem(uint(id))

	if err != nil {
		logger.ErrorF("error getting item: %v", err.Error())
		utils.SendError(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SendSuccess(c, "get-item", item)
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
	request := utils.UpdateItemRequest{}

	if err := c.BindJSON(&request); err != nil {
		utils.SendError(c, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}

	if err := request.Validate(); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	updatedItem, err := service.UpdateItem(uint(id), request)

	if err != nil {
		logger.ErrorF("error updating item: %v", err.Error())
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SendSuccess(c, "update-item", updatedItem)
}

func DeleteItem(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	item, err := service.DeleteItem(uint(id))

	if err != nil {
		logger.ErrorF("error deleting item: %v", err.Error())
		utils.SendError(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SendSuccess(c, "delete-item", item)
}
