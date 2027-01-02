package worker

import (
	"fmt"
	"time"

	"github.com/rzxmiko/assignment2/internal/server"
)

func Run(srv *server.Server) {
	ticker := time.NewTicker(5 * time.Second)
	for {
		<-ticker.C
		stats := srv.Stats()
		fmt.Println("requests:", stats.Requests, "keys:", stats.Keys)
	}
}
