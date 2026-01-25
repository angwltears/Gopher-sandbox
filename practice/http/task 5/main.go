package main

import (
	"io"
	"net/http"
	"strconv"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		httpRequestBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		n, err := strconv.Atoi(string(httpRequestBody))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if n < 0 || n > 5 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("out of range"))
		} else {
			switch n {
			case 1:
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("OK"))
			case 2:
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte("not found"))
			case 3:
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("internal server error"))
			case 4:
				w.WriteHeader(http.StatusConflict)
				w.Write([]byte("conflict"))
			case 5:
				w.WriteHeader(http.StatusBadGateway)
				w.Write([]byte("bad gateway"))
			default:
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("out of range1-5"))
			}

		}
	})
	http.ListenAndServe(":8080", nil)
}
