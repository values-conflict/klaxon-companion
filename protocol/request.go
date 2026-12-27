// Package protocol speaks as much of the Klaxon Twist's Wi-Fi protocol as a display needs (see protocol.md at the root of this repository).
//
// It has no hardware or network dependencies, so the same code runs under TinyGo and in a test.
package protocol

// Request is a message which may be sent to a Twist.  Only the requests declared here have any text, so something which can only send a Request cannot send any of the commands which change how the Twist drives.
type Request uint8

// The requests a display needs.
const (
	RequestSpeed Request = iota + 1
	RequestStatus
	RequestSettings
	RequestDistributorMaxSpeed
	RequestHeadlightsOn
	RequestHeadlightsOff
)

// String returns the request as it goes on the wire, or "" for a value which is not one of the declared requests.
func (r Request) String() string {
	switch r {
	case RequestSpeed:
		return "reqData1"
	case RequestStatus:
		return "reqData2"
	case RequestSettings:
		return "start"
	case RequestDistributorMaxSpeed:
		return "DISTR_MAX_SPEED;"
	case RequestHeadlightsOn:
		return "PARAM_HEADLIGHTS;1;"
	case RequestHeadlightsOff:
		return "PARAM_HEADLIGHTS;0;"
	}
	return ""
}
