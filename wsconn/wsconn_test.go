package wsconn_test

import (
	"testing"

	"github.com/values-conflict/klaxon-companion/wsconn"
)

func TestSendRefusesWhatIsNotARequest(t *testing.T) {
	// the zero Conn has no socket, so anything which got as far as writing to one would panic
	if err := new(wsconn.Conn).Send(0); err == nil {
		t.Error("expected an error")
	}
}
