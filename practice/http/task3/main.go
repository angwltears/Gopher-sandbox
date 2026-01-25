package main

import "net/http"

func main() {
	http.HandleFunc("/dog/", FirstHandler)
	http.HandleFunc("/cat/", SecondHandler)
	http.HandleFunc("/cow/", ThirdHandler)
	err := http.ListenAndServe(":9090", nil)
	if err != nil {
		panic(err)
	}
}
func FirstHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("I'm a dog, and i say woof!"))
}
func SecondHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("I'm a cat, and i say meow!"))
}
func ThirdHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("I'm a cow abd i say Moooo!"))
}
