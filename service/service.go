package service

import (
	"nlost-api/config"

	"gorm.io/gorm"
)

var (
	db *gorm.DB
)

func InitService() {
	db = config.GetMySql()
}
