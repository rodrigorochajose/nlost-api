package model

import "gorm.io/gorm"

type Loot struct {
	gorm.Model
	ItemId     int `json:"itemId"`
	Item       Item
	Chance     float32 `json:"chance"`
	Quantidade int     `json:"quantidade"`
}
