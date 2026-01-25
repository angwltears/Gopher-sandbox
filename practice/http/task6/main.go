package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		for k, v := range r.Header {
			fmt.Println(k, v)
		}
		fmt.Println("Приветствую, уважаемый", r.Header.Get("MyName"))
	})
	http.ListenAndServe(":8080", nil)
}
