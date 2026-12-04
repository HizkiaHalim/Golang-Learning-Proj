package main

import (
	"fmt"
	"net/http"
	"simple-user-api/handler"
)

func main() {

	http.HandleFunc("/", index)
	http.HandleFunc("/get-name", handler.GetName)
	http.HandleFunc("/change-email", handler.ChangeEmail)
	http.HandleFunc("/add-user", handler.AddPushData)
	fmt.Println("Simple api project is running on :8080")
	http.ListenAndServe(":8080", nil)
}

func index(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Hit index berhasil")

	data := []string{"Pertama", "Kedua", "Ketiga", "Keempat"}

	for _, val := range data {
		fmt.Fprintln(w, val)
	}
}
