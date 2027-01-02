package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/rzxmiko/assignment2/internal/server"
	"github.com/rzxmiko/assignment2/internal/store"
	"github.com/rzxmiko/assignment2/internal/worker"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.New(st)
	stop := make(chan struct{})
	done := make(chan struct{})
	go worker.Run(srv, stop, done)
	go http.ListenAndServe(":8080", srv.Routes())
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	<-signals
	close(stop)
	<-done
	fmt.Println("server stopped")
}
