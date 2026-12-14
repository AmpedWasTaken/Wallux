package snapshot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestArchiveReopenAndCorruption(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "history")
	a := Archive{Dir: dir}
	if entries, err := a.List(); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("listing created history", err)
	}
	first, err := a.Save(firewall.Demo(), "before", []RecoveryObservation{{At: time.Now().UTC(), Title: "kept", Evidence: "test observation"}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.Save(firewall.Demo(), "after", nil)
	if err != nil || first == second {
		t.Fatal(second, err)
	}
	reopened := Archive{Dir: dir}
	s, err := reopened.Open(first)
	if err != nil || s.Label != "before" || s.Integrity() != "checksum-verified" || len(s.Recovery) != 1 || s.Recovery[0].Title != "kept" {
		t.Fatal(s, err)
	}
	if err := os.WriteFile(filepath.Join(dir, second), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := reopened.List()
	if err != nil || len(entries) != 2 || entries[0].ID != second || entries[0].Error == "" || entries[1].ID != first || entries[1].Error != "" {
		t.Fatal(entries, err)
	}
	if _, err := reopened.Open("../outside"); err == nil {
		t.Fatal("accepted traversal")
	}
}

func TestArchiveRefusesUnsafeFilesAndPartialInventory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "history")
	a := Archive{Dir: dir}
	inv := firewall.Demo()
	inv.Warnings = []string{"partial"}
	if _, err := a.Save(inv, "", nil); err == nil {
		t.Fatal("saved incomplete inventory")
	}
	id, err := a.Save(firewall.Demo(), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, id)
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Open(id); err == nil {
		t.Fatal("accepted public file")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/null", path); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Open(id); err == nil {
		t.Fatal("accepted symlink")
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := a.List(); err == nil {
		t.Fatal("accepted public archive")
	}
}
