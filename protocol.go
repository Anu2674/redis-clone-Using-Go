package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// RespType represents the type of a RESP message
type RespType int

const (
	SimpleString RespType = iota
	Error
	Integer
	BulkString
	Array
)

// RespValue represents a parsed RESP message
type RespValue struct {
	Type  RespType
	Value string        // For simple strings, errors, integers, and bulk strings
	Array []*RespValue  // For arrays
}

// RespParser reads and parses RESP protocol messages
type RespParser struct {
	reader *bufio.Reader
}

// NewRespParser creates a new RESP parser for a connection
func NewRespParser(conn net.Conn) *RespParser {
	return &RespParser{
		reader: bufio.NewReader(conn),
	}
}

// Parse reads the next RESP message from the connection
// This method blocks until a complete message is received
func (p *RespParser) Parse() (*RespValue, error) {
	// Read the first byte to determine the type
	firstByte, err := p.reader.ReadByte()
	if err != nil {
		return nil, err
	}

	switch firstByte {
	case '+':
		// Simple String: +OK\r\n
		return p.parseSimpleString()
	case '-':
		// Error: -ERR\r\n
		return p.parseError()
	case ':':
		// Integer: :1000\r\n
		return p.parseInteger()
	case '$':
		// Bulk String: $6\r\nHELLO!\r\n
		return p.parseBulkString()
	case '*':
		// Array: *2\r\n$3\r\nSET\r\n...
		return p.parseArray()
	default:
		return nil, fmt.Errorf("invalid RESP type: %c", firstByte)
	}
}

// parseSimpleString reads a simple string: +OK\r\n
func (p *RespParser) parseSimpleString() (*RespValue, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	// Remove \r\n
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	return &RespValue{
		Type:  SimpleString,
		Value: line,
	}, nil
}

// parseError reads an error: -ERR\r\n
func (p *RespParser) parseError() (*RespValue, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	return &RespValue{
		Type:  Error,
		Value: line,
	}, nil
}

// parseInteger reads an integer: :1000\r\n
func (p *RespParser) parseInteger() (*RespValue, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	return &RespValue{
		Type:  Integer,
		Value: line,
	}, nil
}

// parseBulkString reads a bulk string: $6\r\nHELLO!\r\n
func (p *RespParser) parseBulkString() (*RespValue, error) {
	// Read the length: $6
	lengthStr, err := p.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	lengthStr = strings.TrimSuffix(strings.TrimSuffix(lengthStr, "\n"), "\r")
	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return nil, err
	}

	// Special case: -1 means null bulk string
	if length == -1 {
		return &RespValue{
			Type:  BulkString,
			Value: "",
		}, nil
	}

	// Read exactly 'length' bytes
	data := make([]byte, length)
	_, err = p.reader.Read(data)
	if err != nil {
		return nil, err
	}

	// Read the trailing \r\n
	p.reader.ReadString('\n')

	return &RespValue{
		Type:  BulkString,
		Value: string(data),
	}, nil
}

// parseArray reads an array: *3\r\n$3\r\nSET\r\n$5\r\nhello\r\n$5\r\nworld\r\n
func (p *RespParser) parseArray() (*RespValue, error) {
	// Read the array size: *3
	sizeStr, err := p.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	sizeStr = strings.TrimSuffix(strings.TrimSuffix(sizeStr, "\n"), "\r")
	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		return nil, err
	}

	// Special case: -1 means null array
	if size == -1 {
		return &RespValue{
			Type:  Array,
			Array: nil,
		}, nil
	}

	// Parse each element in the array
	array := make([]*RespValue, size)
	for i := 0; i < size; i++ {
		// Recursively parse each element
		// (Arrays can contain any RESP type, including nested arrays)
		element, err := p.Parse()
		if err != nil {
			return nil, err
		}
		array[i] = element
	}

	return &RespValue{
		Type:  Array,
		Array: array,
	}, nil
}

// SerializeSimpleString converts a simple string to RESP format
func SerializeSimpleString(s string) string {
	return fmt.Sprintf("+%s\r\n", s)
}

// SerializeError converts an error to RESP format
func SerializeError(s string) string {
	return fmt.Sprintf("-%s\r\n", s)
}

// SerializeInteger converts an integer to RESP format
func SerializeInteger(i int) string {
	return fmt.Sprintf(":%d\r\n", i)
}

// SerializeBulkString converts a string to bulk string RESP format
func SerializeBulkString(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}

// SerializeArray converts a slice of strings to array RESP format
func SerializeArray(arr []string) string {
	result := fmt.Sprintf("*%d\r\n", len(arr))
	for _, s := range arr {
		result += SerializeBulkString(s)
	}
	return result
}

// ParseCommand extracts command and arguments from a RESP array
// Example: *3\r\n$3\r\nSET\r\n$5\r\nAlice\r\n$10\r\n9876543210\r\n
// Returns: ["SET", "Alice", "9876543210"]
func ParseCommand(resp *RespValue) ([]string, error) {
	if resp.Type != Array {
		return nil, fmt.Errorf("expected array, got %d", resp.Type)
	}

	if resp.Array == nil {
		return nil, fmt.Errorf("null array")
	}

	result := make([]string, len(resp.Array))
	for i, element := range resp.Array {
		if element.Type != BulkString {
			return nil, fmt.Errorf("expected bulk string in array, got %d", element.Type)
		}
		result[i] = element.Value
	}

	return result, nil
}
