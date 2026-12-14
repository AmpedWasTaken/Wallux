package host

import (
	"encoding/binary"
	"strings"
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
	old := []Interface{{Name: "eth0", RxBytes: 10, TxBytes: 20, RxPackets: 2, TxPackets: 4}}
	now := []Interface{{Name: "eth0", RxBytes: 110, TxBytes: 220, RxPackets: 12, TxPackets: 24}, {Name: "eth1", RxBytes: 1, TxBytes: 1, RxPackets: 1, TxPackets: 1}}
	r := Rates(old, now, 2*time.Second)
	if len(r) != 2 || !r[0].Valid || r[0].RxBPS != 400 || r[0].TxPPS != 10 || r[1].Valid {
		t.Fatalf("unexpected rates: %+v", r)
	}
	if Rates(now, old, time.Second)[0].Valid || Rates(old, now, 0)[0].Valid {
		t.Fatal("reset or invalid interval must not yield a rate")
	}
}

func TestInterfaceErrorsAndDrops(t *testing.T) {
	const table = "Inter-| Receive | Transmit\n face |bytes\n  eth0: 123 12 3 4 0 0 0 0 567 56 7 8 0 0 0 0\n"
	got, w := parseInterfaces(strings.NewReader(table+"veth1: 0 0 0 0 0 0 0 0 0 0 ? 0 0 0 0 0\n"), nil)
	want := Interface{Name: "eth0", RxBytes: 123, TxBytes: 567, RxPackets: 12, TxPackets: 56, RxErrors: 3, TxErrors: 7, RxDrops: 4, TxDrops: 8}
	if len(got) != 1 || got[0] != want || len(w) != 1 || !strings.Contains(w[0], "veth1") {
		t.Fatal(got, w)
	}
	if _, w := parseInterfaces(strings.NewReader(""), nil); len(w) == 0 {
		t.Fatal("empty capture")
	}
}
