package socket

import (
	"fmt"
	"io"
	"net"
)

// DefaultSocketPath is the default path for the Unix domain socket used for
// communication between the CLI client and the running daemon.
const DefaultSocketPath = "/run/fw-fanctrl/.fw-fanctrl.commands.sock"

// Client connects to the daemon's Unix domain socket to send commands.
type Client struct {
	socketPath string
}

// NewClient creates a new socket client that connects to the given path.
func NewClient(socketPath string) *Client {
	return &Client{socketPath: socketPath}
}

// Send connects to the Unix domain socket, sends the command as UTF-8, reads the
// full response until the server closes the connection, and returns the response string.
func (c *Client) Send(command string) (string, error) {
	conn, err := net.Dial("unix", c.socketPath)
	if err != nil {
		return "", fmt.Errorf("failed to connect to daemon: %w", err)
	}
	defer conn.Close()

	_, err = conn.Write([]byte(command))
	if err != nil {
		return "", fmt.Errorf("failed to send command: %w", err)
	}

	// Shut down the write side to signal end of request.
	unixConn, ok := conn.(*net.UnixConn)
	if ok {
		if err := unixConn.CloseWrite(); err != nil {
			return "", fmt.Errorf("failed to close write side: %w", err)
		}
	}

	// Read the full response until the server closes the connection.
	response, err := io.ReadAll(conn)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return string(response), nil
}
