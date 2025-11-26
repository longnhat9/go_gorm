package controller

import (
	"github.com/go-chi/render"
	"net/http"
)

type Response struct {
	Data      interface{} `json:"data"`
	Message   string      `json:"message"`
	Success   bool        `json:"success"`
	ErrorCode string      `json:"errorCode"`
}

func BadRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	w.WriteHeader(http.StatusBadRequest)
	w.Header().Set(http.StatusText(http.StatusBadRequest), err.Error())
	response := Response{
		Data:      nil,
		Message:   "bad request: " + err.Error(),
		Success:   false,
		ErrorCode: err.Error(),
	}
	render.JSON(w, r, &response)
	return
}

func InternalServerErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	w.WriteHeader(http.StatusInternalServerError)
	w.Header().Set(http.StatusText(http.StatusInternalServerError), err.Error())
	response := Response{
		Data:      nil,
		Message:   "internal server error: " + err.Error(),
		Success:   false,
		ErrorCode: err.Error(),
	}
	render.JSON(w, r, &response)
	return
}

func SuccessResponse(w http.ResponseWriter, r *http.Request, data interface{}) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set(http.StatusText(http.StatusOK), http.StatusText(http.StatusOK))
	response := Response{
		Data:      data,
		Message:   "success",
		Success:   true,
		ErrorCode: "",
	}
	render.JSON(w, r, &response)
	return
}
