package config

import (
	"nlost-api/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitMySql() (*gorm.DB, error) {
	log := GetLogger("mysql")

	dsn := "rodrigo:rodrigo@tcp(127.0.0.1:3306)/nlostDB?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Error("mysql opening error: %v", err)
		return nil, err
	}

	err = db.AutoMigrate(&model.Item{}, &model.Loot{}, &model.Quest{}, &model.QuestLoot{})

	if err != nil {
		log.Error("mysql migration error: %v", err)
		return nil, err
	}

	return db, nil
}
