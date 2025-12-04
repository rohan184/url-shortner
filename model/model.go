package model

import (
	"gorm.io/gorm"
)

type Model struct {
	gorm.Model
	Url          string
	ShortenedUrl string
}

func (m *Model) TableName() string {
	return "UST"
}
