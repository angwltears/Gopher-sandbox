package server

import "net/http"

type HTTPServer struct {
	HTTPHandlers *HTTPHandlers
}

func NewHTTPServer(h *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		HTTPHandlers: h,
	}
}
func (s *HTTPServer) StartServer() error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /books/", s.HTTPHandlers.HandleAddBook)
	mux.HandleFunc("PATCH /books/{id}", s.HTTPHandlers.HandleCompleteBook)
	mux.HandleFunc("DELETE /books/{id}", s.HTTPHandlers.HandleDeleteBook)
	mux.HandleFunc("GET /books/{id}", s.HTTPHandlers.HandleGetBook)
	mux.HandleFunc("GET /books", s.HTTPHandlers.HandleGetAllBooks)
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		return err
	}
	return nil
}
