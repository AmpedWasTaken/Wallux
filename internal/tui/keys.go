package tui

import (
	"context"
	"time"
)

type key int

const (
	keyUp key = 256 + iota
	keyDown
	keyRight
	keyLeft
	keyShiftTab
)

// decodeKeys distinguishes a standalone Escape from common terminal sequences.
// Unknown escape sequences are ignored, never interpreted as application actions.
func decodeKeys(ctx context.Context, input <-chan byte, output chan<- key) {
	defer close(output)
	var pending []byte
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	timer.Stop()
	var timeout <-chan time.Time
	send := func(k key) bool {
		select {
		case output <- k:
			return true
		case <-ctx.Done():
			return false
		}
	}
	clear := func() {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timeout = nil
		pending = nil
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-timeout:
			if len(pending) == 1 && !send(27) {
				return
			}
			clear()
		case b, ok := <-input:
			if !ok {
				return
			}
			if len(pending) == 0 {
				if b == 27 {
					pending = append(pending, b)
					timer.Reset(45 * time.Millisecond)
					timeout = timer.C
				} else if !send(key(b)) {
					return
				}
				continue
			}
			pending = append(pending, b)
			if len(pending) == 2 && b != '[' && b != 'O' {
				clear()
				continue
			}
			if len(pending) >= 3 && b >= 0x40 && b <= 0x7e {
				k := key(0)
				switch string(pending) {
				case "\x1b[A", "\x1bOA":
					k = keyUp
				case "\x1b[B", "\x1bOB":
					k = keyDown
				case "\x1b[C", "\x1bOC":
					k = keyRight
				case "\x1b[D", "\x1bOD":
					k = keyLeft
				case "\x1b[Z":
					k = keyShiftTab
				}
				clear()
				if k != 0 && !send(k) {
					return
				}
			} else if len(pending) > 32 {
				clear()
			}
		}
	}
}
