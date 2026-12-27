# Klaxon Companion

Custom firmware for a small companion device affixed to a wheelchair, connected to the Klaxon Twist power assist's always-listening Wi-Fi server.

This project is unofficial and is not affiliated with Klaxon.

## Development

The firmware will be built with [TinyGo](https://tinygo.org/).  Whatever doesn't touch hardware is plain Go, so it builds and tests on a laptop without a board or a Twist:

- `protocol/` -- the [Twist's protocol](protocol.md), and the state read from it
- `wsconn/` -- the WebSocket connection to a Twist
- `faketwist/` -- a stand-in for a Twist
- `cmd/twistcapture` -- records what a real Twist says ([how to run it](TESTING.md))

```console
$ go test ./...
$ go run ./cmd/faketwist
```
