package socket

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"

	"github.com/ivanvc/fw-fanctrl/internal/output"
)

// maxCommandSize bounds how many bytes are read for a single command, so a
// misbehaving local client can't force unbounded memory growth.
const maxCommandSize = 4 << 20 // 4 MiB

// CommandHandler is a function type that processes commands received over the socket.
// It takes a command name and its arguments, and returns a Result.
type CommandHandler func(command string, args []string) output.Result

// Server is a Unix domain socket server that listens for commands and dispatches
// them to a CommandHandler.
type Server struct {
	socketPath   string
	listener     net.Listener
	handler      CommandHandler
	outputFormat output.Format
}

// NewServer creates a new Server with the given socket path, command handler,
// and output format for formatting responses.
func NewServer(socketPath string, handler CommandHandler, outputFormat output.Format) *Server {
	return &Server{
		socketPath:   socketPath,
		handler:      handler,
		outputFormat: outputFormat,
	}
}

// Start creates the socket directory if needed, removes any existing socket file,
// binds a Unix domain socket, sets permissions to 0777, and starts accepting
// connections in a goroutine.
func (s *Server) Start() error {
	// Create the directory if it doesn't exist.
	dir := filepath.Dir(s.socketPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create socket directory %s: %w", dir, err)
	}

	// Remove existing socket file if present.
	if err := os.Remove(s.socketPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove existing socket %s: %w", s.socketPath, err)
	}

	// Listen on Unix domain socket.
	listener, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on socket %s: %w", s.socketPath, err)
	}
	s.listener = listener

	// Set socket file permissions to 0777 so any user can send commands.
	if err := os.Chmod(s.socketPath, 0777); err != nil {
		_ = listener.Close()
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	// Start the accept loop in a goroutine.
	go s.acceptLoop()

	return nil
}

// Stop closes the listener, which causes the accept loop to exit.
func (s *Server) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

// acceptLoop accepts connections one at a time and handles each sequentially.
func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			// Listener was closed, exit the loop.
			return
		}
		s.handleConnection(conn)
	}
}

// handleConnection reads the full command from the connection (until the client
// closes its write side), parses the data as shell-tokenized args, invokes the
// handler, writes the response, shuts down the write side, and closes the connection.
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Read until EOF (the client signals end-of-request via CloseWrite), bounded
	// by maxCommandSize. A single Read call could return a short read for large
	// payloads even though more data is still arriving.
	raw, err := io.ReadAll(io.LimitReader(conn, maxCommandSize))
	if err != nil || len(raw) == 0 {
		s.writeResponse(conn, &output.ErrorResult{Reason: "failed to read command"})
		return
	}

	// Parse the received bytes as shell-tokenized args.
	data := string(raw)
	tokens, err := shellTokenize(data)
	if err != nil || len(tokens) == 0 {
		s.writeResponse(conn, &output.ErrorResult{Reason: "failed to parse command"})
		return
	}

	// Extract command (first token) and args (remaining tokens).
	// Check for --output-format flag to override the server's default format per-request.
	requestFormat := s.outputFormat
	if len(tokens) >= 3 && tokens[0] == "--output-format" {
		switch tokens[1] {
		case "JSON", "json":
			requestFormat = output.FormatJSON
		case "NATURAL", "natural":
			requestFormat = output.FormatNatural
		}
		tokens = tokens[2:]
	}

	if len(tokens) == 0 {
		s.writeResponseWithFormat(conn, &output.ErrorResult{Reason: "failed to parse command"}, requestFormat)
		return
	}

	command := tokens[0]
	args := tokens[1:]

	// Call handler and get result.
	result := s.handler(command, args)

	// Write the formatted response.
	s.writeResponseWithFormat(conn, result, requestFormat)
}

// writeResponse formats the result and writes it to the connection using the
// server's default output format, then shuts down the write side.
func (s *Server) writeResponse(conn net.Conn, result output.Result) {
	s.writeResponseWithFormat(conn, result, s.outputFormat)
}

// writeResponseWithFormat formats the result with the given format and writes it
// to the connection, then shuts down the write side to signal end-of-response.
func (s *Server) writeResponseWithFormat(conn net.Conn, result output.Result, format output.Format) {
	response := output.FormatResult(result, format)
	_, _ = conn.Write([]byte(response))

	// Shut down write side to signal end-of-response.
	if unixConn, ok := conn.(*net.UnixConn); ok {
		_ = unixConn.CloseWrite()
	}
}

// shellTokenize splits a string into tokens following shell-like tokenization rules:
// - Tokens are separated by whitespace (spaces and tabs)
// - Double-quoted strings preserve content (without quotes)
// - Single-quoted strings preserve content (without quotes)
// - Backslash escapes the next character inside double quotes
func shellTokenize(input string) ([]string, error) {
	var tokens []string
	var current []byte
	inSingle := false
	inDouble := false

	i := 0
	for i < len(input) {
		ch := input[i]

		switch {
		case inSingle:
			if ch == '\'' {
				inSingle = false
			} else {
				current = append(current, ch)
			}
		case inDouble:
			switch {
			case ch == '\\' && i+1 < len(input):
				// Backslash escape inside double quotes.
				i++
				current = append(current, input[i])
			case ch == '"':
				inDouble = false
			default:
				current = append(current, ch)
			}
		case ch == '\'':
			inSingle = true
		case ch == '"':
			inDouble = true
		case ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r':
			if len(current) > 0 {
				tokens = append(tokens, string(current))
				current = current[:0]
			}
		default:
			current = append(current, ch)
		}
		i++
	}

	// Check for unclosed quotes.
	if inSingle || inDouble {
		return nil, fmt.Errorf("unclosed quote in input")
	}

	// Append any remaining token.
	if len(current) > 0 {
		tokens = append(tokens, string(current))
	}

	return tokens, nil
}
