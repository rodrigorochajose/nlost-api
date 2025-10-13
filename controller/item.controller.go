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

	if err := c.ShouldBindJSON(&request); err != nil {
		utils.SendError(c, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}

	if err := request.Validate(); err != nil {
		logger.ErrorF("validation error: %v", err.Error())
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	item := model.Item{
		SprId:         request.SprId,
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

func ExportItemsXML(c *gin.Context) {
	err := service.ExportItemsXML()

	if err != nil {
		logger.ErrorF("error generating items.xml : %v", err.Error())
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SendSuccess(c, "generate-items.xml", "success")
}

func ImportItemsXML(c *gin.Context) {
	var body map[string]interface{}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	filePathVal, ok := body["filePath"]
	if !ok {
		utils.SendError(c, http.StatusBadRequest, "filePath not sent")
		return
	}

	filePath, ok := filePathVal.(string)
	if !ok {
		utils.SendError(c, http.StatusBadRequest, "filePath must be string")
		return
	}

	items, err := service.ImportItemsXML(filePath)

	if err != nil {
		logger.ErrorF("error importing items.xml : %v", err.Error())
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SendSuccess(c, "importing-items.xml", items)
}
