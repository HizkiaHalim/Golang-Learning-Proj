package handler

import (
	"net/http"
	"simple-crud/controller"
)

func ProductHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		err := controller.GetProduct(w, r)
		if err != nil {
			panic(err)
		}
	case http.MethodPost:
		err := controller.AddProduct(w, r)
		if err != nil {
			panic(err)
		}
	}
}

func ProductParamHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		err := controller.GetProductWithId(w, r)
		if err != nil {
			panic(err)
		}
	case http.MethodPut:
		err := controller.PutProduct(w, r)
		if err != nil {
			panic(err)
		}
	case http.MethodDelete:
		err := controller.DeleteProduct(w, r)
		if err != nil {
			panic(err)
		}
	case http.MethodPost:
		err := controller.AddProduct(w, r)
		if err != nil {
			panic(err)
		}
	}

}
