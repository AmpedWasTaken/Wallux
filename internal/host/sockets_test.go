package host

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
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

func TestConnectionSamplingEvidence(t *testing.T) {
	t0 := time.Unix(100, 0)
	c := Connection{Protocol: "tcp", Local: "[::ffff:192.0.2.1]:80", Remote: "192.0.2.10:4321", inode: "14"}
	first := State{Namespace: "ns", Connections: []Connection{c}}
	second := State{Namespace: "ns", Connections: []Connection{c}, Links: []Link{{Name: "eth0", Addresses: []string{"192.0.2.1/24"}}}}
	second.matchLocalAddresses()
	second.Connections[0].State = "ESTABLISHED"
	second.TrackConnections(first, t0, t0.Add(5*time.Second))
	if v := second.Connections[0]; v.AddressInterface != "eth0" || v.ObservedSince != t0 {
		t.Fatal(v)
	}
	second.Links = append(second.Links, Link{Name: "eth1", Addresses: []string{"192.0.2.1/32"}})
	second.matchLocalAddresses()
	if second.Connections[0].AddressInterface != "" {
		t.Fatal("ambiguous address")
	}
	for _, change := range []string{"inode", "gap", "namespace", "missing", "peer"} {
		next := State{Namespace: "ns", Connections: []Connection{c}}
		now := t0.Add(time.Second * 10)
		switch change {
		case "inode":
			next.Connections[0].inode = "15"
		case "gap":
			now = now.Add(time.Minute)
		case "namespace":
			next.Namespace = ""
		case "missing":
			next.Connections[0].inode = "0"
		case "peer":
			next.Connections[0].Remote = "192.0.2.3:4321"
		}
		next.TrackConnections(second, t0.Add(time.Second*5), now)
		if !next.Connections[0].ObservedSince.IsZero() {
			t.Fatal(change)
		}
	}
}
