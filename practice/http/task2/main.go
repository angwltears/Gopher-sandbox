package main

import (
	"fmt"
	"math/rand"
	"net/http"
)

func main() {
	http.HandleFunc("/", MainHandler)
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println(err)
	}
}
func MainHandler(w http.ResponseWriter, r *http.Request) {
	var i = rand.Intn(9) + 1
	storage := [10]string{
		"Hello World", "Privet mir", "VacanoNima", "Zdorovenki Buly",
		"Nihao", "Darova Bratishka", "HI nice man", "Ola", "Ave", "Halo",
	}
	w.Write([]byte(storage[i]))
	return

}
