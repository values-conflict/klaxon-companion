// Package wsconn connects to a Twist over its WebSocket.
package wsconn

import (
	"fmt"

	"github.com/values-conflict/klaxon-companion/protocol"

	"golang.org/x/net/websocket"
)

// URL is where a Twist listens on its own network.
const URL = "ws://192.168.1.1:1337/"

// nothing asked for by a display is anywhere near this long, and a microcontroller has no memory to spare for something which is
const maxMessage = 4096

// Conn is a [protocol.Conn] over a WebSocket.
type Conn struct {
	ws *websocket.Conn
}

// Dial connects to the Twist (or a stand-in for one) at url.
func Dial(url string) (*Conn, error) {
	ws, err := websocket.Dial(url, "", "http://192.168.1.1/")
	if err != nil {
		return nil, fmt.Errorf("wsconn: dialing %s: %w", url, err)
	}
	ws.MaxPayloadBytes = maxMessage
	return &Conn{ws}, nil
}

// Send sends a request.
func (c *Conn) Send(request protocol.Request) error {
	text := request.String()
	if text == "" {
		return fmt.Errorf("wsconn: not a request: %d", request)
	}
	return websocket.Message.Send(c.ws, text)
}

// Receive waits for the next message.
func (c *Conn) Receive() (string, error) {
	var message string
	err := websocket.Message.Receive(c.ws, &message)
	return message, err
}

// Close closes the connection.
func (c *Conn) Close() error {
	return c.ws.Close()
}
