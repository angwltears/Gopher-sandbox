package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type User struct {
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Age       int     `json:"age"`
	IsMarried bool    `json:"isMarried"`
	Height    float64 `json:"height"`
}

func main() {
	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		httpRequestBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var user User
		err = json.Unmarshal(httpRequestBody, &user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Println(user)
	})
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		user := User{
			Name:      "Иван",
			Address:   "Горохова 2",
			Age:       20,
			IsMarried: false,
			Height:    180.5,
		}
		httpResponseBody, err := json.MarshalIndent(user, "", "    ")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write(httpResponseBody)
	})
	http.ListenAndServe(":8080", nil)
}
