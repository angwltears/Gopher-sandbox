package server

import (
	"encoding/json"
	"io"
	"lib/lib"
	"net/http"
)

type HTTPHandlers struct {
	library *lib.Lib
}

func NewHTTPHandlers(l *lib.Lib) *HTTPHandlers {
	return &HTTPHandlers{
		library: l,
	}
}

/*
HandleAddBook
pattern: /books
method:  POST
info:    JSON in HTTPRequestBody

succeed:

	-status code: 201 Created
	-responseBody: JSON represent created task

failed:

	-status code:400, 409, 599...
	-responsebody: JSON with error + time
*/
func (h *HTTPHandlers) HandleAddBook(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var book lib.Book
	err = json.Unmarshal(httpRequestBody, &book)
	if err != nil {
		http.Error(w, "invalid JSON format", http.StatusBadRequest)
		return
	}
	err = h.library.AddBook(book.Title, book.Author, book.Pages)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	responseBook, err := h.library.GetBook(book.Title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	httpResponseBody, err := json.MarshalIndent(responseBook, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(httpResponseBody)
}

/*
HandleCompleteBook
pattern: /books/bookTitle
method:  PATCH
info:    Book Title in pattern

succeed:

	-status code: 200 OK
	-responseBody: JSON represent patched task

failed:

	-status code:400, 404,  409, 500...
	-responsebody: JSON with error + time
*/
func (h *HTTPHandlers) HandleCompleteBook(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("id")
	if title == "" {
		http.Error(w, "pattern id is blank", http.StatusBadRequest)
		return
	}
	err := h.library.CompleteBook(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	book, err := h.library.GetBook(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpResponseBody, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(httpResponseBody)
}

/*HandleGetBook
pattern: /books/bookTitle
method:  GET
info:    Book Title in pattern

succeed:

	-status code: 200 OK
	-responseBody: JSON represent found task

failed:

	-status code:400, 404, 500...
	-responsebody: JSON with error + time
*/

func (h *HTTPHandlers) HandleGetBook(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("id")
	if title == "" {
		http.Error(w, "pattern id is blank", http.StatusBadRequest)
		return
	}
	book, err := h.library.GetBook(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpResponseBody, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(httpResponseBody)
}

/*
HandleGetAllBooks
pattern: /books
method:  GET
info:    no additional info

succeed:

	-status code: 200 OK
	-responseBody: JSON represent found tasks

failed:

	-status code:400, 500
	-responsebody: JSON with error + time
*/
func (h *HTTPHandlers) HandleGetAllBooks(w http.ResponseWriter, r *http.Request) {
	bookList := h.library.GetAllBooks()
	httpResponseBody, err := json.MarshalIndent(bookList, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(httpResponseBody)

}

/*
HandleDeleteBook
pattern: /books/bookTitle
method:  DELETE
info:    no additional info

succeed:

	-status code: 204 OK
	-responseBody:

failed:

	-status code:400, 404, 500...
	-responsebody: JSON with error + time
*/
func (h *HTTPHandlers) HandleDeleteBook(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("id")
	if title == "" {
		http.Error(w, "pattern id is blank", http.StatusBadRequest)
		return
	}
	err := h.library.DeleteBook(title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte(""))
}
