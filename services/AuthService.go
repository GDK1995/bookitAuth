package services

import (
	"bookitAuth/entities"
	"bookitAuth/entitiesDTO"
	"bookitAuth/jwt"
	"bookitAuth/repositories"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	AddUserS(userDTO entitiesDTO.UserRegisterDTO)
	LoginS(auth entitiesDTO.LoginReqDTO) (string, error)
	GetAllUserS() []entities.UserAuth
}

type authService struct {
	authRepository repositories.AuthRepository
	eventService   EventService
}

func NewAuthService(authRepository repositories.AuthRepository, eventService EventService) AuthService {
	return &authService{authRepository: authRepository, eventService: eventService}
}

func (authService *authService) AddUserS(userDTO entitiesDTO.UserRegisterDTO) {
	passwordHashed, err := bcrypt.GenerateFromPassword(
		[]byte(userDTO.PasswordPlain),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return
	}

	auth := entities.UserAuth{
		Email:        userDTO.Email,
		PasswordHash: string(passwordHashed),
		Role:         userDTO.Role,
	}

	id, err := authService.authRepository.AddUser(auth)
	if err != nil {
		return
	}

	userService := entitiesDTO.UserServiceDTO{
		ID:       id,
		Name:     userDTO.Name,
		Surname:  userDTO.Surname,
		Email:    userDTO.Email,
		Phone:    userDTO.Phone,
		Role:     userDTO.Role,
		Position: userDTO.JobPosition,
		HotelId:  userDTO.HotelId,
	}

	authService.eventService.PublishEvent(userService)

	return
}

func (authService *authService) LoginS(auth entitiesDTO.LoginReqDTO) (string, error) {
	user, err := authService.authRepository.GetUserByEmail(auth.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if errTwo := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(auth.PasswordPlain),
	); errTwo != nil {
		return "", errTwo
	}

	token, errThree := jwt.GenerateToken(user.ID)
	if errThree != nil {
		return "", errThree
	}

	return token, nil
}

func (authService *authService) GetAllUserS() []entities.UserAuth {
	return authService.authRepository.GetAllUser()
}
