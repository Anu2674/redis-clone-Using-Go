package main

import (
	"fmt"
	"strconv"
	"strings"
)

// HandleCommand processes a Redis command and returns RESP response
// command: array of strings like ["SET", "key", "value"]
func HandleCommand(store *Store, command []string) string {
	if len(command) == 0 {
		return SerializeError("ERR empty command")
	}

	cmdName := strings.ToUpper(command[0])

	switch cmdName {
	case "PING":
		return handlePing(command)

	case "ECHO":
		return handleEcho(command)

	case "SET":
		return handleSet(store, command)

	case "GET":
		return handleGet(store, command)

	case "DEL":
		return handleDel(store, command)

	case "EXPIRE":
		return handleExpire(store, command)

	case "TTL":
		return handleTTL(store, command)

	case "FLUSHDB":
		return handleFlushDB(store, command)

	default:
		return SerializeError(fmt.Sprintf("ERR unknown command '%s'", cmdName))
	}
}

// handlePing: PING [message]
// PING → responds with PONG
// PING message → responds with message
func handlePing(command []string) string {
	if len(command) == 1 {
		return SerializeSimpleString("PONG")
	}
	// PING with message: return the message back
	return SerializeBulkString(command[1])
}

// handleEcho: ECHO message
// Echoes the message back
func handleEcho(command []string) string {
	if len(command) < 2 {
		return SerializeError("ERR wrong number of arguments for 'echo' command")
	}
	return SerializeBulkString(command[1])
}

// handleSet: SET key value [EX seconds]
// Stores key-value pair
// Optional EX flag for expiration
func handleSet(store *Store, command []string) string {
	if len(command) < 3 {
		return SerializeError("ERR wrong number of arguments for 'set' command")
	}

	key := command[1]
	value := command[2]

	// Check for EX flag (expiration in seconds)
	expirationSeconds := 0
	if len(command) >= 5 && strings.ToUpper(command[3]) == "EX" {
		seconds, err := strconv.Atoi(command[4])
		if err != nil {
			return SerializeError("ERR value is not an integer or out of range")
		}
		expirationSeconds = seconds
	}

	// Store the key-value pair
	if expirationSeconds > 0 {
		store.SetWithExpire(key, value, expirationSeconds)
	} else {
		store.Set(key, value)
	}

	return SerializeSimpleString("OK")
}

// handleGet: GET key
// Retrieves the value for a key
// Returns nil if key doesn't exist or is expired
func handleGet(store *Store, command []string) string {
	if len(command) < 2 {
		return SerializeError("ERR wrong number of arguments for 'get' command")
	}

	key := command[1]

	// Get the value from store
	value, found := store.Get(key)
	if !found {
		return SerializeNull()  // Null bulk string when key not found
	}

	return SerializeBulkString(value)
}

// handleDel: DEL key [key ...]
// Deletes one or more keys
// Returns the number of keys deleted
func handleDel(store *Store, command []string) string {
	if len(command) < 2 {
		return SerializeError("ERR wrong number of arguments for 'del' command")
	}

	deletedCount := 0
	for i := 1; i < len(command); i++ {
		if store.Delete(command[i]) {
			deletedCount++
		}
	}

	return SerializeInteger(deletedCount)
}

// handleExpire: EXPIRE key seconds
// Sets a timeout on a key
// Returns 1 if timeout was set, 0 if key doesn't exist
func handleExpire(store *Store, command []string) string {
	if len(command) < 3 {
		return SerializeError("ERR wrong number of arguments for 'expire' command")
	}

	key := command[1]
	secondsStr := command[2]

	seconds, err := strconv.Atoi(secondsStr)
	if err != nil {
		return SerializeError("ERR value is not an integer or out of range")
	}

	if seconds <= 0 {
		return SerializeError("ERR timeout is negative")
	}

	// Set expiration on the key
	if store.Expire(key, seconds) {
		return SerializeInteger(1)  // Success
	}

	return SerializeInteger(0)  // Key doesn't exist
}

// handleTTL: TTL key
// Returns the remaining time to live in seconds
// Returns -1 if key exists but has no expiration
// Returns -2 if key doesn't exist
func handleTTL(store *Store, command []string) string {
	if len(command) < 2 {
		return SerializeError("ERR wrong number of arguments for 'ttl' command")
	}

	key := command[1]
	ttl := store.TTL(key)

	return SerializeInteger(ttl)
}

// handleFlushDB: FLUSHDB
// Deletes all keys from the store
// Used for testing, not recommended in production
func handleFlushDB(store *Store, command []string) string {
	store.FlushDB()
	return SerializeSimpleString("OK")
}

// SerializeNull returns RESP null bulk string
// Used when key doesn't exist
func SerializeNull() string {
	return "$-1\r\n"
}
