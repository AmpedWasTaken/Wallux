package snapshot

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func TestConcurrentPublish(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "inventory.json")
	results := make(chan error, 8)
	for i := range cap(results) {
		go func() { results <- SaveLabeled(path, firewall.Demo(), fmt.Sprint(i)) }()
	}
	wins := 0
	for range cap(results) {
		if err := <-results; err == nil {
			wins++
		} else if !errors.Is(err, os.ErrExist) {
			t.Fatal(err)
		}
		if s, err := Load(path); err != nil || s.Integrity() != "checksum-verified" {
			t.Fatal("incomplete snapshot", err)
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || wins != 1 {
		t.Fatal(files, wins, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path+".pipe", 0600); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".link", ".pipe"} {
		if _, err := Load(path + ext); err == nil {
			t.Fatal("accepted", ext)
		}
	}
}
