package host

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestDecodeAddress(t *testing.T) {
	raw := "0100007F"
	raw6 := "00000000000000000000000001000000"
	if binary.NativeEndian.Uint16([]byte{1, 0}) == 256 {
		raw = "7F000001"
		raw6 = "00000000000000000000000000000001"
	}
	for input, want := range map[string]string{raw: "127.0.0.1", raw6: "::1", "00000000": "0.0.0.0"} {
		if got, ok := DecodeAddress(input); !ok || got != want {
			t.Fatalf("%s: %s %v", input, got, ok)
		}
	}
	if _, ok := DecodeAddress("bad"); ok {
		t.Fatal("invalid address accepted")
	}
}

func TestRates(t *testing.T) {
	old := []Interface{{"eth0", 10, 20, 2, 4}}
	now := []Interface{{"eth0", 110, 220, 12, 24}, {"eth1", 1, 1, 1, 1}}
	r := Rates(old, now, 2*time.Second)
	if len(r) != 2 || !r[0].Valid || r[0].RxBPS != 400 || r[0].TxPPS != 10 || r[1].Valid {
		t.Fatalf("unexpected rates: %+v", r)
	}
	if Rates(now, old, time.Second)[0].Valid || Rates(old, now, 0)[0].Valid {
		t.Fatal("reset or invalid interval must not yield a rate")
	}
}
