package database

import (
	"context"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"main/model"
)

type Database struct {
	db *gorm.DB
}

func Conn(dsn string) (Database, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return Database{}, err
	}

	db.AutoMigrate(&model.Model{})

	return Database{db: db}, nil
}

func (db *Database) Store(ctx context.Context, model model.Model) (*model.Model, error) {
	tx := db.db.WithContext(ctx).Create(&model)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return &model, nil
}

func (db *Database) GetByShortenedUrl(ctx context.Context, url string) (string, error) {
	var resp string
	tx := db.db.WithContext(ctx).Select("url").Model(&model.Model{}).First(&resp, "shortened_url = ?", url)
	if tx.Error != nil {
		return "", tx.Error
	}

	return resp, nil
}
