package main

import (
	"net/http"

	"github.com/rzxmiko/assignment2/internal/server"
	"github.com/rzxmiko/assignment2/internal/store"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.New(st)
	http.ListenAndServe(":8080", srv.Routes())
}
