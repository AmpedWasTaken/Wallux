package host

import (
	"encoding/binary"
	"encoding/hex"
	"net/netip"
	"time"
)

// DecodeAddress converts the native-endian words in /proc/net socket addresses.
func DecodeAddress(raw string) (string, bool) {
	b, err := hex.DecodeString(raw)
	if err != nil || (len(b) != 4 && len(b) != 16) {
		return "", false
	}
	for i := 0; i < len(b); i += 4 {
		v := binary.BigEndian.Uint32(b[i : i+4])
		binary.NativeEndian.PutUint32(b[i:i+4], v)
	}
	addr, ok := netip.AddrFromSlice(b)
	if !ok {
		return "", false
	}
	return addr.String(), true
}

type Rate struct {
	Name                       string
	RxBPS, TxBPS, RxPPS, TxPPS float64
	Valid                      bool
}

// Rates computes independent interface rates, never aggregating duplicated
// traffic across bridges, virtual devices or loopback.
func Rates(before, after []Interface, elapsed time.Duration) []Rate {
	old := make(map[string]Interface, len(before))
	for _, v := range before {
		old[v.Name] = v
	}
	out := make([]Rate, 0, len(after))
	for _, v := range after {
		r := Rate{Name: v.Name}
		p, ok := old[v.Name]
		if ok && elapsed > 0 && v.RxBytes >= p.RxBytes && v.TxBytes >= p.TxBytes && v.RxPackets >= p.RxPackets && v.TxPackets >= p.TxPackets {
			seconds := elapsed.Seconds()
			r.RxBPS = float64(v.RxBytes-p.RxBytes) * 8 / seconds
			r.TxBPS = float64(v.TxBytes-p.TxBytes) * 8 / seconds
			r.RxPPS = float64(v.RxPackets-p.RxPackets) / seconds
			r.TxPPS = float64(v.TxPackets-p.TxPackets) / seconds
			r.Valid = true
		}
		out = append(out, r)
	}
	return out
}
