package main

import (
	"net/http"

	"github.com/rzxmiko/assignment2/internal/server"
	"github.com/rzxmiko/assignment2/internal/store"
	"github.com/rzxmiko/assignment2/internal/worker"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.New(st)
	go worker.Run(srv)
	http.ListenAndServe(":8080", srv.Routes())
}
