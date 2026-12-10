package tui

import (
	"context"
	"testing"
	"time"
)

func TestDecodeKeys(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := make(chan byte, 64)
	out := make(chan key, 64)
	go decodeKeys(ctx, in, out)
	for _, b := range []byte("\x1b[A\x1b[B\x1b[Zq") {
		in <- b
	}
	for _, want := range []key{keyUp, keyDown, keyShiftTab, 'q'} {
		select {
		case got := <-out:
			if got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		case <-time.After(time.Second):
			t.Fatal("missing key")
		}
	}
	in <- 27
	select {
	case got := <-out:
		if got != 27 {
			t.Fatalf("got %d", got)
		}
	case <-time.After(time.Second):
		t.Fatal("missing Escape")
	}
}
