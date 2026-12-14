package main

import (
	"context"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/snapshot"
	"path/filepath"
	"testing"
)

func TestCLIUsageAndInspection(t *testing.T) {
	for _, args := range [][]string{{"unsupported"}, {"managers", "extra"}, {"recovery", "boot", "extra"}, {"status", "oops"}, {"snapshot"}, {"snapshot", "inspect"}, {"diff", "one"}, {"demo", "extra"}} {
		if code := exitCode(run(context.Background(), args)); code != 2 {
			t.Fatal(args, code)
		}
	}
	path := filepath.Join(t.TempDir(), "state")
	if code := exitCode(run(context.Background(), []string{"snapshot", "inspect", path})); code != 1 {
		t.Fatal(code)
	}
	if err := snapshot.SaveLabeled(path, firewall.Demo(), "fixture"); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"snapshot", "inspect", path}); err != nil {
		t.Fatal(err)
	}
	if d := diagnostics(); d.Version == "" || len(d.Tools) == 0 {
		t.Fatal(d)
	}
}
