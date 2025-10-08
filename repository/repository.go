package repository

import (
	"nlost-api/config"

	"gorm.io/gorm"
)

var (
	db *gorm.DB
)

func InitRepository() {
	db = config.GetMySql()
}
