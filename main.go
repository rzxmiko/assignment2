package main

import (
	"net/http"

	"github.com/rzxmiko/assignment2/internal/server"
	"github.com/rzxmiko/assignment2/internal/store"
)

func main() {
	st := store.NewStore[string, string]()
	st.Set("k1", "v1")
	srv := server.New(st)
	http.ListenAndServe(":8080", srv.Routes())
}
