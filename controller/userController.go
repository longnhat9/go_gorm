package controller

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"go_gorm/model"
	"go_gorm/repository"
	"log"
	"net/http"
	"strconv"
)

type userController struct {
	userRepository repository.UserRepository
}

type UserController interface {
	CreateUser(w http.ResponseWriter, r *http.Request)
	UpdateUser(w http.ResponseWriter, r *http.Request)
	DeleteUser(w http.ResponseWriter, r *http.Request)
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

func (u *userController) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		BadRequestResponse(w, r, errors.New("id is required"))
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		BadRequestResponse(w, r, err)
		return
	}
	err = u.userRepository.DeleteUser(id)
	if err != nil {
		InternalServerErrorResponse(w, r, err)
		return
	}
	SuccessResponse(w, r, nil)
	return
}

func NewUserController() UserController {
	return &userController{
		userRepository: repository.NewUserRepository(),
	}
}
