package main

import (
	"log"
	"os"
	"strconv"

	"github.com/btsomogyi/grpc-error-bridge/service-b/server"
)

func main() {
	port := 50052
	if p := os.Getenv("PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			port = parsed
		}
	}

	serviceCAddress := "localhost:50053"
	if addr := os.Getenv("SERVICE_C_ADDRESS"); addr != "" {
		serviceCAddress = addr
	}

	log.Printf("Service B starting on port %d", port)
	log.Printf("Connecting to Service C at %s", serviceCAddress)

	server, err := server.NewServer(serviceCAddress)
	if err != nil {
		log.Fatalf("Failed to create Service B server: %v", err)
	}

	if err := server.Start(port); err != nil {
		log.Fatalf("Failed to start Service B server: %v", err)
	}
}