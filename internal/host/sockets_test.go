package host

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestLocalSocketClassification(t *testing.T) {
	text := "sl local_address rem_address st\n 0: 0100007F:01BB 00000000:0000 0A 0 0 0 0 0 11\n 1: 0100007F:01BB 0100007F:0FA0 01 0 0 0 0 0 12\n invalid\n"
	for _, proto := range []string{"tcp", "udp"} {
		var s State
		err := s.readSocketTable(context.Background(), proto, strings.NewReader(text))
		if err == nil || len(s.Sockets) != 1 || len(s.Connections) != 1 || s.Sockets[0].Binding() != "Loopback" || s.Connections[0].Remote != "127.0.0.1:4000" {
			t.Fatal(s, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var s State
	if !errors.Is(s.readSocketTable(ctx, "tcp", strings.NewReader(text)), context.Canceled) {
		t.Fatal("cancellation lost")
	}
	if _, ok := endpoint("0100007F:01BB", true); ok {
		t.Fatal("invalid address family")
	}
}
