package repository

import (
	"go_gorm/config"
	"go_gorm/model"
	"log"
)

type userRepository struct{}

type UserRepository interface {
	CreateUser(user *model.User) (*model.User, error)
	UpdateUser(user *model.User) (*model.User, error)
	DeleteUser(id int) error
}

func (u *userRepository) CreateUser(user *model.User) (*model.User, error) {
	db := config.GetDB()
	if err := db.Debug().Create(&user).Error; err != nil {
		log.Println("Failed to create user: ", err)
		return nil, err
	}
	return user, nil
}

func (u *userRepository) UpdateUser(user *model.User) (*model.User, error) {
	db := config.GetDB()
	result := db.Debug().Updates(&user)
	//rowEffected := result.RowsAffected
	//if rowEffected == 0 {
	//	log.Println("no record effect when update user")
	//	return nil, gorm.ErrRecordNotFound
	//}
	resultErr := result.Error
	if resultErr != nil {
		log.Println("Failed to update user: ", resultErr)
		return nil, resultErr
	}
	return user, nil
}

func (u *userRepository) DeleteUser(id int) error {
	db := config.GetDB()
	if err := db.Debug().Delete(&model.User{}, id).Error; err != nil {
		return err
	}
	return nil
}

func NewUserRepository() UserRepository {
	return &userRepository{}
}
