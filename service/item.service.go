package service

import (
	"nlost-api/model"
)

func GetItems() (*[]model.Item, error) {
	var items []model.Item

	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}

	return &items, nil
}

func GetItem() {

}

func CreateItem(item model.Item) (*model.Item, error) {

	if err := db.Create(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func UpdateItem() {

}

func DeleteItem() {

}
