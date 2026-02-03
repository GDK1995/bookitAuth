package repositories

import (
	"bookitAuth/entities"
	"fmt"

	"gorm.io/gorm"
)

type AuthRepository interface {
	AddUser(user entities.UserAuth) (int, error)
	GetUserByEmail(email string) (entities.UserAuth, error)
	GetAllUser() []entities.UserAuth
}

type authRepository struct {
	gormDB *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{gormDB: db}
}

func (authRepository *authRepository) AddUser(user entities.UserAuth) (int, error) {
	err := authRepository.gormDB.Create(&user).Error
	if err != nil {
		return 0, err
	}

	return user.ID, nil
}

func (authRepository *authRepository) GetUserByEmail(email string) (entities.UserAuth, error) {
	var user entities.UserAuth
	result := authRepository.gormDB.First(&user, "email = ?", email)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return entities.UserAuth{}, fmt.Errorf("user with email %s not found", email)
		}
		return entities.UserAuth{}, result.Error
	}
	return user, nil
}

func (authRepository *authRepository) GetAllUser() []entities.UserAuth {
	var users []entities.UserAuth
	authRepository.gormDB.Find(&users)
	return users
}
