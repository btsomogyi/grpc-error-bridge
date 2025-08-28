package main

import (
	"log"
	"os"

	"github.com/btsomogyi/grpc-error-bridge/service-a/client"
)

func main() {
	serviceBAddress := "localhost:50052"
	if addr := os.Getenv("SERVICE_B_ADDRESS"); addr != "" {
		serviceBAddress = addr
	}

	log.Printf("Service A starting - connecting to Service B at %s", serviceBAddress)

	// Create client connection to Service B
	client, err := client.NewClient(serviceBAddress)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	log.Printf("Connected to Service B successfully")

	// Run the comprehensive demonstration
	client.RunDemo()

	log.Printf("Demonstration completed")
}