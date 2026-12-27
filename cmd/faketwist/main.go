// Command faketwist serves a pretend Klaxon Twist.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/values-conflict/klaxon-companion/faketwist"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:1337", `address to listen on (":1337" lets a board on the network connect)`)
	flag.Parse()

	twist := &faketwist.Twist{
		Unexpected: func(message string) {
			log.Printf("unexpected message: %q", message)
		},
	}
	log.Printf("pretending to be a Twist on %s", *listen)
	log.Fatal(http.ListenAndServe(*listen, twist))
}
