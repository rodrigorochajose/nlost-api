package model

import "gorm.io/gorm"

type Quest struct {
	gorm.Model
	Uid          int    `json:"uid"`
	Storagequest int    `json:"storagequest"`
	Premydays    int    `json:"premydays"`
	Lorexp       int    `json:"lorexp"`
	Experiencia  int    `json:"experiencia"`
	Level        int    `json:"level"`
	Mostrar      bool   `json:"mostrar"`
	Name         string `json:"name"`
	City         string `json:"city"`
	Loots        []QuestLoot
}

type QuestLoot struct {
	gorm.Model
	QuestId uint
	LootId  uint
	Loot    Loot
}
