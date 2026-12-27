package protocol

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Conn is a message-at-a-time connection to a Twist.  Send only takes a [Request], so whatever holds a Conn cannot send anything else.
type Conn interface {
	Send(Request) error
	Receive() (string, error)
	Close() error
}

// ErrQuiet means the Twist stopped answering, as it will if it is switched off without closing the connection.
var ErrQuiet = errors.New("twist: stopped answering")

const (
	defaultInterval = 500 * time.Millisecond
	defaultQuiet    = 4 * time.Second
)

// Session polls a Twist and keeps a [State] up to date.
type Session struct {
	Conn Conn

	// Toggle flips the headlights each time something is received from
	// it.
	Toggle <-chan struct{}
	// Update, if set, is called with the state whenever it may have
	// changed.
	Update func(State)
	// Malformed, if set, is called with each message which could not be
	// understood, and why.
	Malformed func(message string, err error)

	// Interval is how often the speed is asked for, with the status
	// asked for every other time.  Zero means 500ms, as in the web app.
	Interval time.Duration
	// Quiet is how long the Twist may say nothing before it is given up
	// on.  Zero means 4s.
	Quiet time.Duration
}

// Run asks for the settings and then polls until ctx is done or the connection fails, so it always returns an error.  It closes Conn before returning.
func (s Session) Run(ctx context.Context) error {
	if s.Interval <= 0 {
		s.Interval = defaultInterval
	}
	if s.Quiet <= 0 {
		s.Quiet = defaultQuiet
	}

	done := make(chan struct{})
	defer close(done)
	defer s.Conn.Close()

	messages := make(chan string)
	failed := make(chan error, 1)
	go func() {
		for {
			message, err := s.Conn.Receive()
			if err != nil {
				failed <- err
				return
			}
			select {
			case messages <- message:
			case <-done:
				return
			}
		}
	}()

	if err := s.send(RequestSettings, RequestDistributorMaxSpeed, RequestSpeed, RequestStatus); err != nil {
		return err
	}

	var state State
	update := func() {
		if s.Update != nil {
			s.Update(state)
		}
	}

	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()
	heard := time.Now()
	wantStatus := false

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case err := <-failed:
			return fmt.Errorf("twist: receiving: %w", err)

		case message := <-messages:
			heard = time.Now()
			if err := state.Apply(message); errors.Is(err, ErrUnavailable) {
				return err
			} else if err != nil {
				if s.Malformed != nil {
					s.Malformed(message, err)
				}
				continue
			}
			update()

		case _, ok := <-s.Toggle:
			if !ok {
				s.Toggle = nil
				continue
			}
			// there is no "toggle" on the wire, and guessing which way to go is worse than doing nothing
			if state.Headlights == nil {
				if err := s.send(RequestSettings); err != nil {
					return err
				}
				continue
			}
			on := !*state.Headlights
			request := RequestHeadlightsOff
			if on {
				request = RequestHeadlightsOn
			}
			// show what was asked for right away (so a second press flips it back), then read back what the Twist says
			if err := s.send(request, RequestSettings); err != nil {
				return err
			}
			state.Headlights = &on
			update()

		case <-ticker.C:
			if time.Since(heard) > s.Quiet {
				return ErrQuiet
			}
			requests := []Request{RequestSpeed}
			if wantStatus {
				requests = append(requests, RequestStatus)
			}
			wantStatus = !wantStatus
			if err := s.send(requests...); err != nil {
				return err
			}
		}
	}
}

func (s Session) send(requests ...Request) error {
	for _, request := range requests {
		if err := s.Conn.Send(request); err != nil {
			return fmt.Errorf("twist: sending %q: %w", request, err)
		}
	}
	return nil
}
