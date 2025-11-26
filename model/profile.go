package model

import (
	"gorm.io/gorm"
	"time"
)

type Profile struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Address     string         `json:"address"`
	PhoneNumber string         `json:"phoneNumber"`
	UserId      uint           `json:"userId"`
	CreatedAt   *time.Time     `json:"createdAt"`
	UpdatedAt   *time.Time     `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
