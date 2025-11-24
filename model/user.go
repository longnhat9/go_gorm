package model

import (
	"gorm.io/gorm"
	"time"
)

type Address struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Name   string `json:"name"`
	UserId uint   `json:"userId"`
}

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name"`
	Email     string         `json:"email"`
	Age       int            `json:"age"`
	CreatedAt *time.Time     `json:"created_at"`
	UpdatedAt *time.Time     `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Address   Address        `json:"address" gorm:"foreignKey:UserId" constraint:"OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

//func (u *User) BeforeUpdate(tx *gorm.DB) error {
//	if u.ID == 0 {
//		tx.Create()
//	}
//}

//func (u *User) AfterUpdate(tx *gorm.DB) error {
//	if u.ID == 4 {
//		if err := tx.Debug().Create(&u).Error; err != nil {
//			return err
//		}
//	}
//	return nil
//}
