// Package faketwist stands in for a Klaxon Twist, answering a display's requests with made-up readings, so that things can be tried without a real one.
//
// It follows protocol.md.  Where that is silent, it assumes that replies end with ";" and that a "SlaveUpdate" follows each status reply.
package faketwist

import (
	"fmt"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/net/websocket"
)

// Twist is a pretend power assist.  The zero value is ready to use, has its headlights off, and like the real thing serves one client at a time.
type Twist struct {
	// Unexpected, if set, is called with each message which a display
	// has no business sending.
	Unexpected func(message string)

	mu         sync.Mutex
	busy       bool
	headlights bool
}

// Headlights reports whether the headlights have been left on.
func (t *Twist) Headlights() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.headlights
}

// ServeHTTP accepts a WebSocket connection.  Unlike [websocket.Handler], it does not care about the Origin.
func (t *Twist) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	websocket.Server{Handler: t.serve}.ServeHTTP(w, r)
}

func (t *Twist) serve(ws *websocket.Conn) {
	t.mu.Lock()
	accepted := !t.busy
	t.busy = true
	t.mu.Unlock()

	greeting := "NOTAVAILABLE"
	if accepted {
		greeting = "connection accepted"
		defer func() {
			t.mu.Lock()
			defer t.mu.Unlock()
			t.busy = false
		}()
	}
	if err := websocket.Message.Send(ws, greeting); err != nil {
		return
	}

	for {
		var message string
		if err := websocket.Message.Receive(ws, &message); err != nil {
			return
		}
		if !accepted {
			continue // hanging up is left to the client, as the web app does it
		}
		for _, reply := range t.replies(message) {
			if err := websocket.Message.Send(ws, reply); err != nil {
				return
			}
		}
	}
}

// the requests are spelled out here instead of taken from the protocol package, so that a typo there cannot agree with itself
func (t *Twist) replies(message string) []string {
	switch message {
	case "reqData1":
		return []string{"1;6.5;"}

	case "reqData2":
		return []string{
			"2;1;80;0;25;14;70;37;1234;0;42;",
			"SlaveUpdate;2;80;1;",
		}

	case "start":
		headlights := 0
		if t.Headlights() {
			headlights = 1
		}
		return []string{fmt.Sprintf("start;2;2;2;3;2;12;0;3;%d;1;1;3;3;", headlights)}

	case "DISTR_MAX_SPEED;":
		return []string{"DISTR_MAX_SPEED;15;"}

	case "PARAM_HEADLIGHTS;0;", "PARAM_HEADLIGHTS;1;":
		t.mu.Lock()
		defer t.mu.Unlock()
		t.headlights = message == "PARAM_HEADLIGHTS;1;"

	// the rest only ask for something, and are what cmd/twistcapture sends on top of a display's requests
	case "GET_TWIST_TYPE;":
		return []string{"GET_TWIST_TYPE;n;"}

	case "DRIVE_ALARM;":
		return []string{"DRIVE_ALARM;0;0;"}

	default:
		if part, ok := strings.CutPrefix(message, "VERSION;"); ok {
			return []string{"VERSION;" + strings.TrimSuffix(part, ";") + ";1.5.0;"}
		}
		if t.Unexpected != nil {
			t.Unexpected(message)
		}
	}
	return nil
}
