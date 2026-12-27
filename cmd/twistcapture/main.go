// Command twistcapture records what a Klaxon Twist says, for checking protocol.md and the protocol package against a real one.  See TESTING.md.
//
// It only sends requests which ask for something, plus the headlights if told to.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/values-conflict/klaxon-companion/protocol"
	"github.com/values-conflict/klaxon-companion/wsconn"

	"golang.org/x/net/websocket"
)

// the web app polls at this rate
const interval = 500 * time.Millisecond

type capture struct {
	ws       *websocket.Conn
	received chan string
	closed   chan error

	start  time.Time
	heard  time.Time     // when the last message arrived
	gap    time.Duration // the longest silence while polling
	polled bool          // whether polling was reached
	kinds  map[string]int
	state  protocol.State
}

func (c *capture) line(format string, args ...any) {
	fmt.Printf("%9.3f %s\n", time.Since(c.start).Seconds(), fmt.Sprintf(format, args...))
}

func (c *capture) send(message string) bool {
	c.line("> %q", message)
	if err := websocket.Message.Send(c.ws, message); err != nil {
		c.line("# send failed: %v", err)
		return false
	}
	return true
}

// wait records whatever arrives in the next d, and reports whether it is worth carrying on
func (c *capture) wait(ctx context.Context, d time.Duration) bool {
	deadline := time.After(d)
	for {
		select {
		case message := <-c.received:
			c.gap = max(c.gap, time.Since(c.heard))
			c.heard = time.Now()
			c.line("< %q", message)
			kind, _, _ := strings.Cut(message, ";")
			c.kinds[kind]++
			err := c.state.Apply(message)
			if err != nil {
				c.line("# protocol: %v", err)
			}
			if errors.Is(err, protocol.ErrUnavailable) {
				return false // the web app hangs up here, so we do too
			}
		case err := <-c.closed:
			c.line("# connection ended: %v", err)
			return false
		case <-ctx.Done():
			c.line("# interrupted")
			return false
		case <-deadline:
			return true
		}
	}
}

func (c *capture) run(ctx context.Context, listen, poll time.Duration, headlights protocol.Request) {
	c.line("# listening for %v without sending anything", listen)
	if !c.wait(ctx, listen) {
		return
	}

	// what the web app asks on connecting (less the serial number and MAC addresses, which identify the Twist), plus the drive alarm
	for _, query := range []string{
		"start",
		"DISTR_MAX_SPEED;",
		"GET_TWIST_TYPE;",
		"VERSION;MASTER;",
		"VERSION;DRIVE;",
		"VERSION;PARAMETERS;",
		"VERSION;BASECOMMAND;",
		"VERSION;HANDLEBAR;",
		"VERSION;ATTENDANT;",
		"DRIVE_ALARM;",
	} {
		if !c.send(query) || !c.wait(ctx, 200*time.Millisecond) {
			return
		}
	}

	if headlights != 0 {
		if !c.send(headlights.String()) || !c.wait(ctx, time.Second) {
			return
		}
	}

	c.line("# polling for %v", poll)
	c.heard, c.gap, c.polled = time.Now(), 0, true
	// count a silence which never ends, as when the Twist is switched off
	defer func() { c.gap = max(c.gap, time.Since(c.heard)) }()
	for tick := range int(poll / interval) {
		if !c.send("reqData1") {
			return
		}
		if tick%2 == 0 && !c.send("reqData2") {
			return
		}
		// every five seconds, to notice settings changed some other way
		if tick%10 == 0 && !c.send("start") {
			return
		}
		if !c.wait(ctx, interval) {
			return
		}
	}
}

// summary prints what the protocol package made of it all, to compare with what the Twist and the web app show
func (c *capture) summary() {
	fmt.Printf("\n# messages received, by type: %v\n", c.kinds)
	if c.polled {
		fmt.Printf("# longest silence while polling: %v\n", c.gap.Round(time.Millisecond))
	}
	if s := c.state.Speed; s != nil {
		fmt.Printf("# speed: %v km/h\n", *s)
	}
	if s := c.state.Status; s != nil {
		fmt.Printf("# battery: %d%% (reported as %d), %v V, %v A, %.0f W\n", s.ShownBattery(), s.Battery, s.Volts, s.Amps, s.Watts())
		fmt.Printf("# range: %v km, trip: %v km, odometer: %v km\n", s.Range, s.Trip, s.Odometer)
	}
	if s := c.state.Command; s != nil {
		fmt.Printf("# command: %v, battery %d%%, charging: %t\n", s.Type, s.Battery, s.Charging)
	}
	if s := c.state.Headlights; s != nil {
		fmt.Printf("# headlights on: %t\n", *s)
	}
	fmt.Printf("# maximum speeds: handlebar %d km/h, distributor %d km/h\n", c.state.HandlebarMaxSpeed, c.state.DistributorMaxSpeed)
}

func main() {
	url := flag.String("url", wsconn.URL, "Twist to connect to")
	listen := flag.Duration("listen", 5*time.Second, "how long to listen before sending anything")
	poll := flag.Duration("poll", 30*time.Second, "how long to poll for")
	headlights := flag.String("headlights", "", `also switch the headlights "on" or "off"`)
	flag.Parse()

	var request protocol.Request
	switch *headlights {
	case "":
	case "on":
		request = protocol.RequestHeadlightsOn
	case "off":
		request = protocol.RequestHeadlightsOff
	default:
		log.Fatalf(`-headlights must be "on" or "off", not %q`, *headlights)
	}

	config, err := websocket.NewConfig(*url, "http://192.168.1.1/")
	if err != nil {
		log.Fatal(err)
	}
	config.Dialer = &net.Dialer{Timeout: 10 * time.Second}
	ws, err := websocket.DialConfig(config)
	if err != nil {
		log.Fatal(err)
	}
	defer ws.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c := &capture{
		ws:       ws,
		received: make(chan string),
		closed:   make(chan error, 1),
		start:    time.Now(),
		heard:    time.Now(),
		kinds:    map[string]int{},
	}
	go func() {
		for {
			var message string
			if err := websocket.Message.Receive(ws, &message); err != nil {
				c.closed <- err
				return
			}
			c.received <- message
		}
	}()

	fmt.Printf("# %s, %s\n", c.start.UTC().Format("2006-01-02T15:04:05Z"), *url)
	c.run(ctx, *listen, *poll, request)
	c.summary()
}
