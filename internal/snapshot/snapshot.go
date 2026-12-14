package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

const maxSnapshotSize = 64 << 20

type RecoveryObservation struct {
	At              time.Time
	Title, Evidence string
}

type Snapshot struct {
	Label     string `json:",omitempty"`
	Version   int
	Created   time.Time
	Inventory firewall.Inventory
	Checksum  string `json:",omitempty"`

	Recovery []RecoveryObservation `json:",omitempty"`
}

func (s Snapshot) digest() (string, error) {
	s.Checksum = ""
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// Integrity reports corruption detection, not authenticity.
func (s Snapshot) Integrity() string {
	if s.Version == 1 {
		return "legacy-unverified"
	}
	if s.Version == 2 {
		h, err := s.digest()
		if err == nil && h == s.Checksum {
			return "checksum-verified"
		}
	}
	return "invalid"
}

func Save(path string, i firewall.Inventory) error {
	return SaveLabeled(path, i, "")
}
func validLabel(v string) bool {
	return utf8.ValidString(v) && utf8.RuneCountInString(v) <= 80 && strings.IndexFunc(v, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) }) < 0
}
func SaveLabeled(path string, i firewall.Inventory, label string) error {
	return SaveRecorded(path, i, label, nil)
}

// SaveRecorded publishes an observation, not a restorable ruleset.
func SaveRecorded(path string, i firewall.Inventory, label string, recovery []RecoveryObservation) error {
	if !validLabel(label) {
		return fmt.Errorf("invalid label (up to 80 printable characters)")
	}
	s := Snapshot{Version: 2, Created: time.Now().UTC(), Inventory: i, Label: label, Recovery: recovery}
	h, err := s.digest()
	if err != nil {
		return err
	}
	s.Checksum = h
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if len(data)+1 > maxSnapshotSize {
		return fmt.Errorf("snapshot exceeds size limit")
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	f, err := os.CreateTemp(filepath.Dir(path), ".wallux-snapshot-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, err = f.Write(append(data, '\n'))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	// Publish only a complete file. A competing writer cannot be overwritten.
	if err = os.Link(tmp, path); err != nil {
		return err
	}
	if err = os.Remove(tmp); err != nil {
		return fmt.Errorf("snapshot published, cleanup failed: %w", err)
	}
	if err = dir.Sync(); err != nil {
		return fmt.Errorf("snapshot published, directory sync failed: %w", err)
	}
	return nil
}

func Load(path string) (Snapshot, error) {
	var s Snapshot
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return s, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return s, err
	}
	if !info.Mode().IsRegular() {
		return s, fmt.Errorf("snapshot must be a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSnapshotSize+1))
	if err != nil {
		return s, err
	}
	if len(data) > maxSnapshotSize {
		return s, fmt.Errorf("snapshot exceeds size limit")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err = d.Decode(&s); err != nil {
		return s, err
	}
	if err = d.Decode(new(any)); err != io.EOF {
		return s, fmt.Errorf("unexpected trailing snapshot content")
	}
	if s.Version != 1 && s.Version != 2 {
		return s, fmt.Errorf("unsupported snapshot version")
	}
	if !validLabel(s.Label) {
		return s, fmt.Errorf("invalid snapshot label")
	}
	if s.Integrity() == "invalid" {
		return s, fmt.Errorf("snapshot checksum mismatch")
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
