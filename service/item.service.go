package service

import (
	"nlost-api/model"
	"nlost-api/repository"
	"nlost-api/utils"
)

func GetItems() (*[]model.Item, error) {
	return repository.GetItems()
}

func GetItem(id uint) (*model.Item, error) {
	return repository.GetItem(id)
}

func CreateItem(item model.Item) (*model.Item, error) {
	if err := repository.CreateItem(&item); err != nil {
		return nil, err
	}

	return &item, nil
}

func UpdateItem(id uint, data utils.UpdateItemRequest) (*model.Item, error) {
	item, err := repository.GetItem(id)

	if err != nil {
		return nil, err
	}

	if data.Image != nil {
		item.Image = *data.Image
	}
	if data.Name != nil {
		item.Name = data.Name
	}
	if data.Description != nil {
		item.Description = data.Description
	}
	if data.Article != nil {
		item.Article = data.Article
	}
	if data.Plural != nil {
		item.Plural = data.Plural
	}
	if data.ContainerSize != nil {
		item.ContainerSize = data.ContainerSize
	}
	if data.DecayTo != nil {
		item.DecayTo = data.DecayTo
	}
	if data.Duration != nil {
		item.Duration = data.Duration
	}
	if data.Floorchange != nil {
		item.Floorchange = data.Floorchange
	}
	if data.RotateTo != nil {
		item.RotateTo = data.RotateTo
	}
	if data.SlotType != nil {
		item.SlotType = data.SlotType
	}
	if data.Type != nil {
		item.Type = data.Type
	}
	if data.WalkStack != nil {
		item.WalkStack = data.WalkStack
	}
	if data.WeaponType != nil {
		item.WeaponType = data.WeaponType
	}
	if data.Weight != nil {
		item.Weight = data.Weight
	}
	if data.Worth != nil {
		item.Worth = data.Worth
	}

	if err := repository.UpdateItem(item); err != nil {
		return nil, err
	}

	return item, nil
}

func DeleteItem(id uint) (*model.Item, error) {
	item, err := repository.GetItem(id)

	if err != nil {
		return nil, err
	}

	if err := repository.DeleteItem(item); err != nil {
		return nil, err
	}

	return item, nil
}
