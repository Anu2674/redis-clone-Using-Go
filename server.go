package main

import (
	"fmt"
	"log"
	"net"
)

// Server holds the state of the Redis-compatible server.
type Server struct {
	port  string
	store *Store  // In-memory data store
}

// NewServer creates a new server instance.
func NewServer(port string, store *Store) *Server {
	return &Server{
		port:  port,
		store: store,
	}
}

// Start begins listening for incoming TCP connections.
// For each new connection, we spawn a goroutine to handle it.
// This allows multiple clients to be served concurrently without blocking.
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", s.port, err)
	}
	defer listener.Close()

	log.Printf("Listening on port %s", s.port)

	// Infinite loop: accept incoming connections and spawn a handler goroutine for each.
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		// Spawn a new goroutine to handle this client.
		// The goroutine runs concurrently with the main accept loop,
		// so the server can accept the next connection without waiting.
		go s.handleConnection(conn)
	}
}

// handleConnection reads from and writes to a single client connection.
// Each client runs in its own goroutine, so multiple clients don't block each other.
// Phase 2: Now using RESP protocol for proper Redis communication.
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()
	log.Printf("[%s] Client connected", clientAddr)

	// Create a RESP parser for this connection
	parser := NewRespParser(conn)

	for {
		// Read a RESP message (blocks until complete message received)
		resp, err := parser.Parse()
		if err != nil {
			log.Printf("[%s] Error parsing RESP: %v", clientAddr, err)
			return
		}

		// Parse the command from the RESP array
		// Example: *3\r\n$3\r\nSET\r\n$5\r\nAlice\r\n$10\r\n9876543210\r\n
		// Results in: ["SET", "Alice", "9876543210"]
		command, err := ParseCommand(resp)
		if err != nil {
			log.Printf("[%s] Error parsing command: %v", clientAddr, err)
			response := SerializeError("ERR invalid command format")
			conn.Write([]byte(response))
			continue
		}

		if len(command) == 0 {
			continue
		}

		log.Printf("[%s] Command: %v", clientAddr, command)

		// Phase 3: Handle commands (SET, GET, DEL, EXPIRE, TTL, PING, ECHO, FLUSHDB)
		// Pass the command to HandleCommand which processes it and returns RESP response
		response := HandleCommand(s.store, command)

		// Send the RESP formatted response
		if _, err := conn.Write([]byte(response)); err != nil {
			log.Printf("[%s] Error writing response: %v", clientAddr, err)
			return
		}
	}
}
