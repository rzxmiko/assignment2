package worker

import (
	"fmt"
	"time"

	"github.com/rzxmiko/assignment2/internal/server"
)

func Run(srv *server.Server, stop chan struct{}, done chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	for {
		select {
		case <-ticker.C:
			stats := srv.Stats()
			fmt.Println("requests:", stats.Requests, "keys:", stats.Keys)
		case <-stop:
			ticker.Stop()
			fmt.Println("worker stopped")
			close(done)
			return
		}
	}
}
