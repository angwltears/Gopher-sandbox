package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
)

type Message struct {
	Header       string `json:"header"`
	PostIndex    int    `json:"postIndex"`
	Text         string `json:"text"`
	IsTerminable bool   `json:"isTerminable"`
}

var storage = make(map[int]Message)
var mtx = &sync.Mutex{}

func main() {
	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		httpRequestBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var message Message

		err = json.Unmarshal(httpRequestBody, &message)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mtx.Lock()
		defer mtx.Unlock()
		var id int
		for {
			id = rand.Intn(10000)
			if _, ok := storage[id]; !ok {
				break
			}
		}
		storage[id] = message
		fmt.Println("Message added. ID: ", id, "Text: ", message)
		fmt.Println("Current Storage:", storage)
	})
	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		httpRequestBody, err := io.ReadAll(r.Body)
		if err != nil {
			fmt.Println(err)
			return
		}
		id, err := strconv.Atoi(string(httpRequestBody))
		if err != nil {
			fmt.Println(err)
			return
		}
		mtx.Lock()
		if _, ok := storage[id]; ok {
			delete(storage, id)
			fmt.Println("Message deleted: ", id)
		} else {
			fmt.Println("Message not found with ID: ", id)
		}
		mtx.Unlock()
	})
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		httpRequestBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		num, err := strconv.Atoi(string(httpRequestBody))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mtx.Lock()
		info, ok := storage[num]
		mtx.Unlock()
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		httpResponseBody, err := json.MarshalIndent(info, "", "    ")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write(httpResponseBody)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		mtx.Lock()
		defer mtx.Unlock()
		queryIndex := r.URL.Query().Get("index")
		queryTerminable := r.URL.Query().Get("isTerminable")
		var filterIndex int
		var filterTerminable bool
		var err error
		useIndexFilter := queryIndex != ""
		useTerminableFilter := queryTerminable != ""
		if useIndexFilter {
			filterIndex, err = strconv.Atoi(queryIndex)
			if err != nil {
				http.Error(w, "Bad index param", http.StatusBadRequest)
				return
			}
		}

		if useTerminableFilter {
			filterTerminable, err = strconv.ParseBool(queryTerminable)
			if err != nil {
				http.Error(w, "Bad isTerminable param", http.StatusBadRequest)
				return
			}
		}
		dto := []Message{}

		for _, v := range storage {
			if useIndexFilter && v.PostIndex != filterIndex {
				continue
			}
			if useTerminableFilter && v.IsTerminable != filterTerminable {
				continue
			}
			dto = append(dto, v)
		}
		httpResponseBody, err := json.MarshalIndent(dto, "", "    ")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write(httpResponseBody)
	})
	http.ListenAndServe(":8080", nil)

}
