package main

import (
	"log"
	"os"
	"strconv"

	"github.com/btsomogyi/grpc-error-bridge/service-c/server"
)

func main() {
	port := 50053
	if p := os.Getenv("PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			port = parsed
		}
	}

	log.Printf("Service C starting on port %d", port)

	server := server.NewServer()
	if err := server.Start(port); err != nil {
		log.Fatalf("Failed to start Service C server: %v", err)
	}
}