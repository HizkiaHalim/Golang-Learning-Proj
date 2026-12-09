package main

import (
	"fmt"
	"net/http"
	"simple-crud/handler"
)

func main() {

	Domain()
}

func Domain() {
	http.HandleFunc("/products", handler.ProductHandler)
	http.HandleFunc("/products/{idProduct}", handler.ProductParamHandler)

	fmt.Println("Simple crud project is running on :3000")
	http.ListenAndServe(":3000", nil)

}

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Simple Crud Project Is Running..")
}
