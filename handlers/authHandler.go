package handlers

import (
	"bookitAuth/entities"
	"bookitAuth/entitiesDTO"
	"bookitAuth/services"
	"encoding/json"
	"fmt"
	"net/http"
)

type AuthHandler interface {
	RegisterUser(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
	GetAllUsers(w http.ResponseWriter, r *http.Request)
}

type authHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) AuthHandler {
	return &authHandler{authService: authService}
}

func (authHandler *authHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var userDTO entitiesDTO.UserRegisterDTO
	err := json.NewDecoder(r.Body).Decode(&userDTO)
	if err != nil {
		fmt.Println(err)
		return
	}

	authHandler.authService.AddUserS(userDTO)
}

func (authHandler *authHandler) Login(w http.ResponseWriter, r *http.Request) {
	var userAuth entitiesDTO.LoginReqDTO
	err := json.NewDecoder(r.Body).Decode(&userAuth)
	if err != nil {
		return
	}
	token, errTwo := authHandler.authService.LoginS(userAuth)
	if errTwo != nil {
		return
	}

	errThree := json.NewEncoder(w).Encode(entities.LoginResponse{
		Token: token,
	})
	if errThree != nil {
		return
	}
}

func (authHandler *authHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	err := json.NewEncoder(w).Encode(authHandler.authService.GetAllUserS())
	if err != nil {
		return
	}
}
