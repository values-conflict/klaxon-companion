package protocol_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/values-conflict/klaxon-companion/protocol"
)

func apply(t *testing.T, state *protocol.State, messages ...string) {
	t.Helper()
	for _, message := range messages {
		if err := state.Apply(message); err != nil {
			t.Fatalf("Apply(%q): %v", message, err)
		}
	}
}

func TestRequestWireText(t *testing.T) {
	for request, want := range map[protocol.Request]string{
		protocol.RequestSpeed:               "reqData1",
		protocol.RequestStatus:              "reqData2",
		protocol.RequestSettings:            "start",
		protocol.RequestDistributorMaxSpeed: "DISTR_MAX_SPEED;",
		protocol.RequestHeadlightsOn:        "PARAM_HEADLIGHTS;1;",
		protocol.RequestHeadlightsOff:       "PARAM_HEADLIGHTS;0;",

		0:   "",
		200: "",
	} {
		if got := request.String(); got != want {
			t.Errorf("Request(%d): got %q, want %q", request, got, want)
		}
	}
}

func TestApplyStatus(t *testing.T) {
	want := protocol.Status{Volts: 25, Range: 14, Battery: 70, Trip: 3.7, Odometer: 123.4, Amps: 4.2}
	for _, message := range []string{
		"2;1;80;0;25;14;70;37;1234;0;42;",
		"2;1;80;0;25;14;70;37;1234;0;42",
	} {
		var state protocol.State
		apply(t, &state, message)
		if *state.Status != want {
			t.Errorf("Apply(%q): got %+v, want %+v", message, *state.Status, want)
		}
	}

	// without a current
	var state protocol.State
	apply(t, &state, "2;1;80;0;25;14;70;37;1234;")
	if state.Status.Amps != 0 || state.Status.Odometer != 123.4 {
		t.Errorf("short status: got %+v", *state.Status)
	}
}

func TestApplyCommand(t *testing.T) {
	for message, want := range map[string]protocol.Command{
		"SlaveUpdate;2;80;1;": {Type: protocol.CommandHandlebar, Battery: 80},
		"SlaveUpdate;1;35;0;": {Type: protocol.CommandJoystick, Battery: 35, Charging: true},
		"SlaveUpdate;0;0;0;":  {Type: protocol.CommandNone},
	} {
		var state protocol.State
		apply(t, &state, message)
		if *state.Command != want {
			t.Errorf("Apply(%q): got %+v, want %+v", message, *state.Command, want)
		}
	}
}

func TestApplyIgnoresOtherMessages(t *testing.T) {
	var state protocol.State
	apply(t, &state, "connection accepted", "VERSION;MASTER;1.5.0", "obstacle detected", "")
	if !reflect.DeepEqual(state, protocol.State{}) {
		t.Errorf("got %+v", state)
	}
}

func TestApplyMalformedLeavesStateAlone(t *testing.T) {
	var state protocol.State
	apply(t, &state, "1;3.5;", "2;1;80;0;25;14;70;37;1234;0;42;", "SlaveUpdate;2;80;1;", "start;2;2;2;3;2;12;0;3;1;1;1;3;3;", "DISTR_MAX_SPEED;15;")
	before := state

	for _, message := range []string{
		"1;",
		"1;fast;",
		"1;NaN;",
		"2;1;80;0;25;14;70;37;",
		"2;1;80;0;25;14;70;37;1234;0;lots;",
		"SlaveUpdate;-1;80;1;",
		"SlaveUpdate;2;80;",
		"start;2;2;2;3;2;20;0;3;",
		"DISTR_MAX_SPEED;255;",
	} {
		if err := state.Apply(message); err == nil {
			t.Errorf("Apply(%q): expected an error", message)
		}
		if !reflect.DeepEqual(state, before) {
			t.Fatalf("Apply(%q) changed the state", message)
		}
	}
}

func TestApplyUnavailable(t *testing.T) {
	var state protocol.State
	if err := state.Apply("NOTAVAILABLE"); !errors.Is(err, protocol.ErrUnavailable) {
		t.Errorf("got %v", err)
	}
}

func TestCopyIsSnapshot(t *testing.T) {
	var state protocol.State
	apply(t, &state, "1;3.5;", "start;2;2;2;3;2;12;0;3;0;1;1;3;3;")
	snapshot := state
	apply(t, &state, "1;9;", "start;2;2;2;3;2;12;0;3;1;1;1;3;3;")
	if *snapshot.Speed != 3.5 || *snapshot.Headlights {
		t.Errorf("snapshot changed: speed %v, headlights %v", *snapshot.Speed, *snapshot.Headlights)
	}
}

func TestShownBattery(t *testing.T) {
	for reported, want := range map[int]int{-5: 0, 0: 0, 49: 49, 50: 50, 67: 75, 84: 100, 85: 100, 101: 100} {
		if got := (protocol.Status{Battery: reported}).ShownBattery(); got != want {
			t.Errorf("battery %d: got %d, want %d", reported, got, want)
		}
	}
}

func TestWatts(t *testing.T) {
	for _, test := range []struct{ amps, want float64 }{
		{4, 100},
		{-2, -50}, // braking
		{0.3, 0},
		{-0.3, 0},
	} {
		if got := (protocol.Status{Volts: 25, Amps: test.amps}).Watts(); got != test.want {
			t.Errorf("%vA: got %vW, want %vW", test.amps, got, test.want)
		}
	}
}

func TestSpeedLimit(t *testing.T) {
	for _, test := range []struct {
		messages []string
		want     int
		known    bool
	}{
		{nil, 0, false},
		{[]string{"SlaveUpdate;1;80;1;"}, 6, true},
		{[]string{"SlaveUpdate;2;80;1;"}, 0, false},
		{[]string{"SlaveUpdate;2;80;1;", "start;2;2;2;3;2;12;0;3;0;1;1;3;3;", "DISTR_MAX_SPEED;15;"}, 12, true},
		{[]string{"SlaveUpdate;2;80;1;", "start;2;2;2;3;2;20;0;3;0;1;1;3;3;", "DISTR_MAX_SPEED;15;"}, 15, true},
		{[]string{"SlaveUpdate;5;80;1;"}, 0, false},
	} {
		var state protocol.State
		apply(t, &state, test.messages...)
		if got, known := state.SpeedLimit(); got != test.want || known != test.known {
			t.Errorf("%q: got %d/%t, want %d/%t", test.messages, got, known, test.want, test.known)
		}
	}
}

// silent is a connection to something which never says anything
type silent struct {
	once   sync.Once
	closed chan struct{}
}

func (s *silent) Send(protocol.Request) error { return nil }

func (s *silent) Receive() (string, error) {
	<-s.closed
	return "", io.EOF
}

func (s *silent) Close() error {
	s.once.Do(func() { close(s.closed) })
	return nil
}

func TestSessionGivesUpOnSilence(t *testing.T) {
	conn := &silent{closed: make(chan struct{})}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := protocol.Session{Conn: conn, Interval: time.Millisecond, Quiet: 20 * time.Millisecond}.Run(ctx)
	if !errors.Is(err, protocol.ErrQuiet) {
		t.Errorf("got %v", err)
	}
	select {
	case <-conn.closed:
	default:
		t.Error("connection left open")
	}
}
