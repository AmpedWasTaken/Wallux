package changes

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Only evidence crosses boots. Never persist commands, handles or decisions.
const evidenceDir = "/var/lib/wallux-recovery"
const evidencePath = evidenceDir + "/pending.json"

type bootRecord struct{ ID, Boot, Baseline string }
type BootReport struct {
	ID           string
	PreviousBoot bool
	Comparison   string
	Warnings     []string
}

func bootID() (string, error) {
	b, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return "", err
	}
	id := strings.ReplaceAll(strings.TrimSpace(string(b)), "-", "")
	if !validDigest(id, 32) {
		return "", fmt.Errorf("unknown boot ID")
	}
	return id, nil
}

func validDigest(s string, n int) bool {
	_, err := hex.DecodeString(s)
	return len(s) == n && err == nil && strings.ToLower(s) == s
}

func pendingBoot() (*bootRecord, error) {
	if _, err := os.Lstat(evidenceDir); os.IsNotExist(err) {
		return nil, nil
	}
	if err := rootDir(evidenceDir); err != nil {
		return nil, err
	}
	var r bootRecord
	if err := readRecovery(evidencePath, &r); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !validDigest(r.ID, 32) || !validDigest(r.Boot, 32) || !validDigest(r.Baseline, 64) {
		return nil, fmt.Errorf("invalid boot evidence")
	}
	return &r, nil
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func recordBoot(id, baseline string) error {
	boot, err := bootID()
	if err != nil {
		return err
	}
	if err = os.Mkdir(evidenceDir, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	if err = syncDirectory(filepath.Dir(evidenceDir)); err != nil {
		return err
	}
	old, err := pendingBoot()
	if err != nil {
		return err
	}
	if old != nil {
		return fmt.Errorf("unresolved transaction %s", old.ID)
	}
	return writeRecovery(evidencePath, bootRecord{id, boot, baseline})
}

func finishBoot(id string) error {
	r, err := pendingBoot()
	if err != nil || r == nil {
		return err
	}
	if r.ID != id {
		return fmt.Errorf("different transaction has boot evidence")
	}
	if err = os.Remove(evidencePath); err != nil {
		return err
	}
	return syncDirectory(evidenceDir)
}

func (r bootRecord) compare(boot string, inv firewall.Inventory) BootReport {
	result := BootReport{r.ID, r.Boot != boot, "unknown", inv.Warnings}
	if len(inv.Warnings) == 0 && len(inv.Sources) > 0 {
		result.Comparison = "different"
		if r.Baseline == Baseline(inv) {
			result.Comparison = "matches"
		}
	}
	return result
}

func InspectBoot(ctx context.Context) (BootReport, error) {
	if err := requireHostRoot(); err != nil {
		return BootReport{}, err
	}
	r, err := pendingBoot()
	if err != nil {
		return BootReport{}, err
	}
	if r == nil {
		return BootReport{Comparison: "no pending record"}, nil
	}
	boot, err := bootID()
	if err != nil {
		return BootReport{}, err
	}
	return r.compare(boot, firewall.Collect(ctx)), nil
}
