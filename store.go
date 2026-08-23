package main

import (
	"sync"
	"time"
)

// Entry represents a stored key-value pair with optional expiration
type Entry struct {
	Value          string
	ExpirationTime time.Time
}

// Store is a thread-safe in-memory key-value store
type Store struct {
	mu   sync.RWMutex                // RWMutex: multiple readers, single writer
	data map[string]*Entry
}

// NewStore creates a new empty store
func NewStore() *Store {
	return &Store{
		data: make(map[string]*Entry),
	}
}

// Set stores a key-value pair (overwrites if exists)
// Thread-safe: uses write lock
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = &Entry{
		Value:          value,
		ExpirationTime: time.Time{},  // No expiration by default
	}
}

// SetWithExpire stores a key-value pair with expiration time
// expirationSeconds: seconds from now when key expires (0 = no expiration)
func (s *Store) SetWithExpire(key, value string, expirationSeconds int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	expirationTime := time.Time{}
	if expirationSeconds > 0 {
		expirationTime = time.Now().Add(time.Duration(expirationSeconds) * time.Second)
	}

	s.data[key] = &Entry{
		Value:          value,
		ExpirationTime: expirationTime,
	}
}

// Get retrieves a value by key
// Returns (value, found)
// Thread-safe: uses read lock (multiple goroutines can read simultaneously)
// Also implements lazy deletion: if key is expired, delete and return not found
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return "", false
	}

	// Check if expired (lazy deletion)
	if !entry.ExpirationTime.IsZero() && time.Now().After(entry.ExpirationTime) {
		// Key is expired, delete it and return not found
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.data, key)
		return "", false
	}

	return entry.Value, true
}

// Delete removes a key from the store
// Thread-safe: uses write lock
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return true
	}
	return false
}

// Expire sets an expiration time on an existing key
// Returns true if key exists and expiration was set, false if key doesn't exist
func (s *Store) Expire(key string, expirationSeconds int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return false
	}

	entry.ExpirationTime = time.Now().Add(time.Duration(expirationSeconds) * time.Second)
	return true
}

// TTL returns time to live in seconds
// Returns:
//   positive number: seconds remaining
//   -1: key exists but no expiration
//   -2: key doesn't exist
func (s *Store) TTL(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok {
		return -2  // Key doesn't exist
	}

	// Check if has expiration
	if entry.ExpirationTime.IsZero() {
		return -1  // Key exists but no expiration
	}

	// Calculate remaining time
	remaining := time.Until(entry.ExpirationTime)
	if remaining <= 0 {
		return -2  // Already expired
	}

	return int(remaining.Seconds())
}

// Size returns the number of keys in the store
// Used for debugging/monitoring
func (s *Store) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// FlushDB clears all data from the store
// Used for testing
func (s *Store) FlushDB() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]*Entry)
}

// StartExpirationSweeper starts a background goroutine that periodically deletes expired keys
// interval: how often to scan for expired keys (e.g., 1 second)
// This implements "active expiration" to complement lazy deletion
func (s *Store) StartExpirationSweeper(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			s.sweepExpiredKeys()
		}
	}()
}

// sweepExpiredKeys scans all keys and deletes expired ones
// Called by the background sweeper goroutine
func (s *Store) sweepExpiredKeys() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	deletedCount := 0

	// Scan all keys and delete expired ones
	for key, entry := range s.data {
		// Check if key has expiration and is expired
		if !entry.ExpirationTime.IsZero() && now.After(entry.ExpirationTime) {
			delete(s.data, key)
			deletedCount++
		}
	}

	// Optional: Log deletion activity (commented out to reduce noise)
	// if deletedCount > 0 {
	//     log.Printf("Expiration sweeper: deleted %d expired keys", deletedCount)
	// }
}
