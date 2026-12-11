package snapshot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestChecksumAndTrailingContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := Save(path, firewall.Demo()); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil || s.Integrity() != "checksum-verified" {
		t.Fatalf("snapshot: %v %v", s.Integrity(), err)
	}
	s.Inventory.Chains[0].Policy = "ACCEPT"
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Load(path); err == nil {
		t.Fatal("accepted altered content")
	}
	if err = os.WriteFile(path, []byte(`{"Version":1} {}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Load(path); err == nil {
		t.Fatal("accepted trailing document")
	}
	if err = os.WriteFile(path, []byte(`{"Version":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = Load(path)
	if err != nil || s.Integrity() != "legacy-unverified" {
		t.Fatal("legacy snapshot compatibility")
	}
}

func TestCompareOrderAndPolicy(t *testing.T) {
	a := Snapshot{Version: 1, Inventory: firewall.Demo()}
	b := a
	b.Inventory.Rules = slices.Clone(a.Inventory.Rules)
	b.Inventory.Chains = slices.Clone(a.Inventory.Chains)
	b.Inventory.Rules[0].Position, b.Inventory.Rules[1].Position = b.Inventory.Rules[1].Position, b.Inventory.Rules[0].Position
	b.Inventory.Chains[0].Policy = "ACCEPT"
	diff := Compare(a, b)
	if len(diff.RuleChanges) != 0 || len(diff.ChainChanges) != 2 || !diff.CoverageComparable {
		t.Fatalf("unexpected comparison: %+v", diff)
	}
	b.Inventory.Warnings = []string{"source unavailable"}
	if Compare(a, b).CoverageComparable {
		t.Fatal("incomplete coverage marked comparable")
	}
}
