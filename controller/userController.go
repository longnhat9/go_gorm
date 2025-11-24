package controller

import (
	"encoding/json"
	"github.com/go-chi/render"
	"go_gorm/model"
	"go_gorm/repository"
	"log"
	"net/http"
)

type userController struct {
	userRepository repository.UserRepository
}

type UserController interface {
	CreateUser(w http.ResponseWriter, r *http.Request)
	UpdateUser(w http.ResponseWriter, r *http.Request)
}

func (u *userController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var payload model.User
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	err := decoder.Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("err decoder body: ", err.Error())
		return
	}
	user, err := u.userRepository.CreateUser(&payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, nil)
		return
	}
	render.JSON(w, r, user)
}

func (u *userController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var payload model.User
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	err := decoder.Decode(&payload)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Println("err decoder body: ", err.Error())
		render.JSON(w, r, nil)
		return
	}
	user, err := u.userRepository.UpdateUser(&payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, nil)
		return
	}
	render.JSON(w, r, user)
}

func NewUserController() UserController {
	return &userController{
		userRepository: repository.NewUserRepository(),
	}
}
