package main

import (
	"fmt"
	"net/http"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Hello World"))
	if err != nil {
		fmt.Println("err:", err.Error())
	}

}
func MainHandler(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Hello from Main!"))
	if err != nil {
		fmt.Println("err:", err.Error())
	}

}
func main() {
	http.HandleFunc("/", Handler)
	http.HandleFunc("/Main", MainHandler)
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Error: ", err.Error())
	}
}
