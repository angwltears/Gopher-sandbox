package main

import (
	server "lib/http"
	"lib/lib"
)

func main() {
	err := server.NewHTTPServer(server.NewHTTPHandlers(lib.NewLib())).StartServer()
	if err != nil {
		panic(err)
	}

}
