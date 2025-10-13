package repository

import (
	"nlost-api/model"
)

func GetItems() ([]model.Item, error) {
	var items []model.Item
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

func GetItem(id uint) (*model.Item, error) {
	var item model.Item
	if err := db.First(&item, id).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func CreateItem(item *model.Item) error {
	return db.Create(item).Error
}

func CreateItems(items []model.Item) error {
	return db.Create(items).Error
}

func UpdateItem(item *model.Item) error {
	return db.Save(item).Error
}

func DeleteItem(item *model.Item) error {
	return db.Delete(item).Error
}
