package snapshot

import (
	"encoding/json"
	"fmt"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"io"
	"os"
	"sort"
	"time"
)

type Snapshot struct {
	Version   int
	Created   time.Time
	Inventory firewall.Inventory
}

func Save(path string, i firewall.Inventory) error {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	e = enc.Encode(Snapshot{1, time.Now().UTC(), i})
	ce := f.Close()
	if e != nil {
		_ = os.Remove(path)
		return e
	}
	if ce != nil {
		_ = os.Remove(path)
	}
	return ce
}
func Load(path string) (Snapshot, error) {
	var s Snapshot
	f, e := os.Open(path)
	if e != nil {
		return s, e
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 64<<20))
	if e = d.Decode(&s); e != nil {
		return s, e
	}
	if s.Version != 1 {
		return s, fmt.Errorf("unsupported snapshot version")
	}
	return s, nil
}

type Change struct {
	Type, Context, Identity string
	Count                   int
}

func Diff(a, b Snapshot) []Change {
	type key struct{ Context, Identity string }
	m := map[key]int{}
	for _, r := range a.Inventory.Rules {
		m[key{r.Context(), r.Identity}]--
	}
	for _, r := range b.Inventory.Rules {
		m[key{r.Context(), r.Identity}]++
	}
	out := []Change{}
	for k, n := range m {
		if n != 0 {
			t := "added"
			if n < 0 {
				t = "removed"
				n = -n
			}
			out = append(out, Change{t, k.Context, k.Identity, n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Context != out[j].Context {
			return out[i].Context < out[j].Context
		}
		return out[i].Identity < out[j].Identity
	})
	return out
}
