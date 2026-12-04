package handler

import (
	"fmt"
	"net/http"
	"simple-user-api/controller"
)

func GetName(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, controller.UserVar.GetUsername())
}

func ChangeEmail(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, controller.UserVar.ChangeEmail("berubah.baru@gmail.com"))
}

func AddPushData(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, controller.UserVar.AddPushData())
}
