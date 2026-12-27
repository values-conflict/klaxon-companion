package faketwist_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/values-conflict/klaxon-companion/faketwist"
	"github.com/values-conflict/klaxon-companion/protocol"
	"github.com/values-conflict/klaxon-companion/wsconn"
)

func dial(t *testing.T, url string) *wsconn.Conn {
	t.Helper()
	conn, err := wsconn.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestSession(t *testing.T) {
	var (
		mu         sync.Mutex
		unexpected []string
	)
	twist := &faketwist.Twist{
		Unexpected: func(message string) {
			mu.Lock()
			defer mu.Unlock()
			unexpected = append(unexpected, message)
		},
	}
	server := httptest.NewServer(twist)
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	running, stop := context.WithCancel(ctx)

	toggle := make(chan struct{})
	states := make(chan protocol.State, 16)
	session := protocol.Session{
		Conn:   dial(t, url),
		Toggle: toggle,
		Update: func(state protocol.State) {
			select {
			case states <- state:
			default: // the state is cumulative, so a later one will do
			}
		},
		Malformed: func(message string, err error) {
			t.Errorf("malformed %q: %v", message, err)
		},
		Interval: 5 * time.Millisecond,
	}
	result := make(chan error, 1)
	go func() { result <- session.Run(running) }()

	waitFor := func(what string, ok func(protocol.State) bool) protocol.State {
		t.Helper()
		for {
			select {
			case state := <-states:
				if ok(state) {
					return state
				}
			case err := <-result:
				t.Fatalf("waiting for %s: session ended: %v", what, err)
			case <-ctx.Done():
				t.Fatalf("waiting for %s: %v", what, ctx.Err())
			}
		}
	}

	state := waitFor("everything", func(s protocol.State) bool {
		return s.Speed != nil && s.Status != nil && s.Command != nil && s.Headlights != nil && s.DistributorMaxSpeed != 0
	})
	if *state.Speed != 6.5 || state.Status.Range != 14 || state.Status.ShownBattery() != 79 || state.Command.Type != protocol.CommandHandlebar || *state.Headlights {
		t.Errorf("speed %v, status %+v, command %+v, headlights %v", *state.Speed, *state.Status, *state.Command, *state.Headlights)
	}
	if limit, ok := state.SpeedLimit(); !ok || limit != 12 {
		t.Errorf("speed limit: %d/%t", limit, ok)
	}

	for _, want := range []bool{true, false} {
		toggle <- struct{}{}
		waitFor("headlights", func(s protocol.State) bool {
			return *s.Headlights == want && twist.Headlights() == want
		})
	}

	second := protocol.Session{Conn: dial(t, url), Interval: 5 * time.Millisecond}
	if err := second.Run(ctx); !errors.Is(err, protocol.ErrUnavailable) {
		t.Errorf("second client: %v", err)
	}

	stop()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Errorf("first client: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(unexpected) != 0 {
		t.Errorf("unexpected messages: %q", unexpected)
	}
}
