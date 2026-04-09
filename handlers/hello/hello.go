package hello

import (
	"go_auth_project/models"
	"go_auth_project/utils"
	"net/http"
)

func Hello(w http.ResponseWriter, r *http.Request) {
	helloMessage := models.MessageResponse{Message: "Hello Manikanta!"}
	utils.WriteJSON(w, http.StatusOK, helloMessage)
}
