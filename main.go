package main

import (
	"flag"
	"log"
	"time"
)

func main() {
	port := flag.String("port", "6379", "TCP port to listen on")
	flag.Parse()

	log.Printf("Starting Redis-compatible server on port %s...", *port)

	// Create the in-memory store
	store := NewStore()

	// Phase 4: Start background expiration sweeper
	// Runs every 1 second to delete expired keys
	store.StartExpirationSweeper(1 * time.Second)
	log.Printf("Started background expiration sweeper (interval: 1 second)")

	// Create and start the server
	server := NewServer(*port, store)
	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
