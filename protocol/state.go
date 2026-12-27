package protocol

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ErrUnavailable means the Twist turned the connection down, which the vendor's web app takes to mean that another client is connected.
var ErrUnavailable = errors.New("twist: not available (is another client connected?)")

// State is what a Twist has said so far.  A nil pointer, or a zero speed, is something it has not said yet.
//
// [State.Apply] replaces what the pointers point at instead of writing through them, so a copy of a State is a snapshot which stays as it was.
type State struct {
	Speed      *float64 // km/h
	Status     *Status
	Command    *Command
	Headlights *bool

	HandlebarMaxSpeed   int // km/h
	DistributorMaxSpeed int // km/h
}

// Status is the reply to [RequestStatus].
type Status struct {
	Volts    float64 // battery voltage
	Range    float64 // estimated range, in km
	Battery  int     // main battery percentage, as reported (see [Status.ShownBattery])
	Trip     float64 // km
	Odometer float64 // km
	Amps     float64 // zero if the Twist does not say
}

// ShownBattery returns the main battery percentage as the vendor's web app shows it, which is not what the Twist reports: anything above 84 is full, and 50 through 84 is stretched over 50 through 100.
func (s Status) ShownBattery() int {
	p := min(max(s.Battery, 0), 100)
	switch {
	case p > 84:
		return 100
	case p > 49:
		return int(math.Round(50 + float64(p-50)*50/34))
	}
	return p
}

// Watts returns the power being drawn.  As in the web app, anything under 10W either way counts as none.
func (s Status) Watts() float64 {
	w := s.Amps * s.Volts
	if math.Abs(w) < 10 {
		return 0
	}
	return w
}

// CommandType is the kind of thing being used to steer.
type CommandType uint8

// The kinds of command known to the web app, numbered as on the wire.
const (
	CommandNone CommandType = iota
	CommandJoystick
	CommandHandlebar
	CommandAnalogJoystick
	CommandSteeringModule
	CommandAttendant
)

// String returns the web app's label for the command.
func (c CommandType) String() string {
	switch c {
	case CommandNone:
		return "Disconnected"
	case CommandJoystick:
		return "Controller"
	case CommandHandlebar:
		return "Handlebar"
	case CommandAnalogJoystick:
		return "Analog Joystick"
	case CommandSteeringModule:
		return "Steering Module"
	case CommandAttendant:
		return "Caregiver throttle"
	}
	return "Unknown"
}

// Command is the connected command and its battery.
type Command struct {
	Type     CommandType
	Battery  int // percentage
	Charging bool
}

// SpeedLimit returns the limit in km/h for the connected command, worked out as the web app does, and false if it has none or not enough is known.
func (s State) SpeedLimit() (int, bool) {
	if s.Command == nil {
		return 0, false
	}
	switch s.Command.Type {
	case CommandJoystick:
		return 6, true
	case CommandHandlebar:
		if s.HandlebarMaxSpeed > 0 && s.DistributorMaxSpeed > 0 {
			return min(s.HandlebarMaxSpeed, s.DistributorMaxSpeed), true
		}
	}
	return 0, false
}

// Apply merges one message from a Twist into the state.  Messages of types a display has no use for are ignored.  A message which cannot be understood is an error, and leaves the state as it was.
func (s *State) Apply(message string) error {
	f := fields(strings.Split(message, ";"))
	switch f[0] {
	case "NOTAVAILABLE":
		return ErrUnavailable

	case "1":
		n, err := f.numbers(1)
		if err != nil {
			return err
		}
		s.Speed = &n[0]

	case "2":
		n, err := f.numbers(4, 5, 6, 7, 8)
		if err != nil {
			return err
		}
		status := Status{
			Volts:    n[0],
			Range:    n[1],
			Battery:  int(n[2]),
			Trip:     math.Trunc(n[3]) / 10,
			Odometer: math.Trunc(n[4]) / 10,
		}
		if len(f) > 10 && f[10] != "" {
			current, err := f.numbers(10)
			if err != nil {
				return err
			}
			status.Amps = current[0] / 10
		}
		s.Status = &status

	case "SlaveUpdate":
		n, err := f.numbers(1, 2, 3)
		if err != nil {
			return err
		}
		if n[0] < 0 || n[0] > math.MaxUint8 {
			return fmt.Errorf("field 1: not a command type: %q", f[1])
		}
		kind := CommandType(n[0])
		s.Command = &Command{
			Type:     kind,
			Battery:  int(n[1]),
			Charging: n[2] == 0 && kind != CommandNone, // the flag is zero *while* charging
		}

	case "start":
		n, err := f.numbers(6, 9)
		if err != nil {
			return err
		}
		on := n[1] != 0
		s.HandlebarMaxSpeed = int(n[0])
		s.Headlights = &on

	case "DISTR_MAX_SPEED":
		n, err := f.numbers(1)
		if err != nil {
			return err
		}
		// the web app takes anything outside this range for corrupted memory
		if n[0] < 6 || n[0] > 20 {
			return fmt.Errorf("field 1: implausible maximum speed: %q", f[1])
		}
		s.DistributorMaxSpeed = int(n[0])
	}
	return nil
}

// fields are the parts of a message, numbered as in protocol.md with the type as field 0.
type fields []string

// numbers reads several fields at once, so that a message is either understood whole or not at all.
func (f fields) numbers(indexes ...int) ([]float64, error) {
	ret := make([]float64, len(indexes))
	for i, index := range indexes {
		if index >= len(f) {
			return nil, fmt.Errorf("field %d: missing", index)
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(f[index]), 64)
		if err != nil {
			return nil, fmt.Errorf("field %d: %w", index, err)
		}
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("field %d: not a finite number: %q", index, f[index])
		}
		ret[i] = n
	}
	return ret, nil
}
