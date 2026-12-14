package changes

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// The production recovery worker is an independent system service, not a
// goroutine of the terminal process. Its durable armed state is written before
// any nft write. On restart after an interruption it rolls back, never reapplies.
const recoveryRoot = "/run/wallux-safe-apply"
const recoveryWindow = 90 * time.Second

type RecoveryStatus struct {
	ID, Phase, Message string
	Deadline           time.Time
	Handles            []uint64 `json:",omitempty"`
}

func (s RecoveryStatus) Finished() bool {
	return s.Phase == "kept" || s.Phase == "rolled-back" || s.Phase == "failed"
}

type recoveryRequest struct {
	ID      string
	Plan    Plan
	Created time.Time
}

func requireHostRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("experimental management requires root")
	}
	a, err := os.Stat("/proc/self/ns/net")
	if err != nil {
		return err
	}
	b, err := os.Stat("/proc/1/ns/net")
	if err != nil {
		return err
	}
	if !os.SameFile(a, b) {
		return fmt.Errorf("system recovery requires the PID 1 network namespace")
	}
	return nil
}
func rootDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != 0 || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("unsafe recovery directory")
	}
	return nil
}
func ensureRecoveryRoot() error {
	if err := requireHostRoot(); err != nil {
		return err
	}
	if err := os.Mkdir(recoveryRoot, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	return rootDir(recoveryRoot)
}
func jobDir(id string) (string, error) {
	if len(id) != 32 {
		return "", fmt.Errorf("invalid recovery ID")
	}
	if _, err := hex.DecodeString(id); err != nil || id != strings.ToLower(id) {
		return "", fmt.Errorf("invalid recovery ID")
	}
	if err := ensureRecoveryRoot(); err != nil {
		return "", err
	}
	dir := filepath.Join(recoveryRoot, id)
	if err := rootDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}
func writeRecovery(path string, value any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".state-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(value); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
func readRecovery(path string, dst any) error {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != 0 || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 16<<20 {
		return fmt.Errorf("unsafe recovery record")
	}
	d := json.NewDecoder(io.LimitReader(f, 16<<20+1))
	d.DisallowUnknownFields()
	if err = d.Decode(dst); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("invalid recovery record")
	}
	return nil
}
func RecoveryState(id string) (RecoveryStatus, error) {
	var s RecoveryStatus
	dir, err := jobDir(id)
	if err != nil {
		return s, err
	}
	err = readRecovery(filepath.Join(dir, "status.json"), &s)
	if err == nil && s.ID != id {
		err = fmt.Errorf("recovery ID mismatch")
	}
	return s, err
}

// Require a root-installed executable so systemd never runs a binary from an
// untrusted build directory or a sudo caller's writable home.
func installedBinary() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("absolute installed executable required")
	}
	for p := path; ; p = filepath.Dir(p) {
		info, e := os.Lstat(p)
		if e != nil {
			return "", e
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Uid != 0 || info.Mode().Perm()&0022 != 0 || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("install Wallux in a root-owned non-writable executable path")
		}
		if p == path && !info.Mode().IsRegular() {
			return "", fmt.Errorf("invalid executable")
		}
		if p == "/" {
			break
		}
	}
	return path, nil
}

// ManagementReady checks installation prerequisites without creating state,
// probing live rules or starting a unit. The worker repeats its own checks.
func ManagementReady() error {
	if err := requireHostRoot(); err != nil {
		return err
	}
	if r, err := pendingBoot(); err != nil {
		return err
	} else if r != nil {
		return fmt.Errorf("unresolved transaction %s, inspect wallux recovery boot", r.ID)
	}
	if _, err := installedBinary(); err != nil {
		return err
	}
	for _, tool := range []string{"nft", "systemd-run"} {
		if _, err := trustedTool(tool); err != nil {
			return err
		}
	}
	info, err := os.Stat("/run/systemd/system")
	if err != nil || !info.IsDir() {
		return fmt.Errorf("independent recovery requires systemd as the system manager")
	}
	return nil
}

func StartRecovery(ctx context.Context, p Plan) (string, error) {
	if err := ManagementReady(); err != nil {
		return "", err
	}
	if err := ensureRecoveryRoot(); err != nil {
		return "", err
	}
	if err := managedPlan(p); err != nil {
		return "", err
	}
	executable, err := installedBinary()
	if err != nil {
		return "", err
	}
	runner, err := trustedTool("systemd-run")
	if err != nil {
		return "", err
	}
	lock, err := os.OpenFile(filepath.Join(recoveryRoot, "lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "", fmt.Errorf("another recovery request is being prepared")
	}
	entries, err := os.ReadDir(recoveryRoot)
	if err != nil {
		return "", err
	}
	if len(entries) >= 1024 {
		return "", fmt.Errorf("recovery history limit; archive finished records before proceeding")
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		s, e := RecoveryState(entry.Name())
		if e != nil || !s.Finished() {
			return "", fmt.Errorf("unfinished recovery %s; resolve it first", entry.Name())
		}
	}
	inv := firewall.Collect(ctx)
	if err = preflightManaged(inv, p); err != nil {
		return "", err
	}
	// preflightManaged rebuilt the typed operations. Keep the durable request
	// independent of the size and contents of the preview.
	p = Plan{Operations: p.Operations, Baseline: p.Baseline}
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(raw[:])
	dir := filepath.Join(recoveryRoot, id)
	if err = os.Mkdir(dir, 0700); err != nil {
		return "", err
	}
	if err = writeRecovery(filepath.Join(dir, "request.json"), recoveryRequest{ID: id, Plan: p, Created: time.Now()}); err != nil {
		return "", err
	}
	if err = writeRecovery(filepath.Join(dir, "status.json"), RecoveryStatus{ID: id, Phase: "pending", Message: "Waiting for independent recovery service"}); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, runner, "--system", "--no-block", "--unit=wallux-recovery-"+id,
		"--property=Restart=on-failure", "--property=RestartSec=2s", "--property=StartLimitIntervalSec=0",
		"--property=UMask=0077", "--property=KillMode=control-group", executable, "recovery-worker", id)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	var diag boundedDiagnostic
	cmd.Stderr = &diag
	cmd.Stdout = io.Discard
	if err = cmd.Run(); err != nil {
		// Ambiguous service launch: do not mark failed or remove recovery records.
		return id, fmt.Errorf("service start uncertain; inspect recovery status: %w: %s", err, diag.data)
	}
	return id, nil
}

func RequestRecovery(id string, keep bool) error {
	s, err := RecoveryState(id)
	if err != nil {
		return err
	}
	if s.Phase != "awaiting" {
		return fmt.Errorf("recovery not awaiting a decision")
	}
	if !time.Now().Before(s.Deadline) {
		return fmt.Errorf("confirmation window expired")
	}
	dir, err := jobDir(id)
	if err != nil {
		return err
	}
	return publishDecision(dir, keep)
}

// Publish a fully written decision atomically without replacing an earlier one.
// The worker must never observe the temporary file or a partial keep decision.
func publishDecision(dir string, keep bool) error {
	f, err := os.CreateTemp(dir, ".decision-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	value := "rollback"
	if keep {
		value = "keep"
	}
	if _, err = f.WriteString(value); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Link(f.Name(), filepath.Join(dir, "decision")); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func readDecision(path string) (string, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return "", fmt.Errorf("unsafe recovery decision")
	}
	data, err := io.ReadAll(io.LimitReader(f, 9))
	if err != nil {
		return "", err
	}
	if string(data) != "keep" && string(data) != "rollback" {
		return "", fmt.Errorf("invalid recovery decision")
	}
	return string(data), nil
}

func RunRecoveryWorker(id string) error {
	dir, err := jobDir(id)
	if err != nil {
		return err
	}
	return worker(dir, id, recoveryWindow, true)
}

func runRecoveryWorker(dir, id string, window time.Duration) error {
	return worker(dir, id, window, false)
}

func worker(dir, id string, window time.Duration, persistent bool) (result error) {
	lock, err := os.OpenFile(filepath.Join(dir, "worker.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	var req recoveryRequest
	if err = readRecovery(filepath.Join(dir, "request.json"), &req); err != nil {
		return err
	}
	if req.ID != id {
		return fmt.Errorf("request ID mismatch")
	}
	if err = managedPlan(req.Plan); err != nil {
		return err
	}
	var s RecoveryStatus
	if err = readRecovery(filepath.Join(dir, "status.json"), &s); err != nil {
		return err
	}
	if s.ID != id {
		return fmt.Errorf("status ID mismatch")
	}
	if persistent && !s.Finished() {
		defer func() {
			if result == nil && s.Finished() {
				result = finishBoot(id)
			}
		}()
	}
	save := func(phase, message string) error {
		s.Phase, s.Message = phase, message
		return writeRecovery(filepath.Join(dir, "status.json"), s)
	}
	recoverRules := func(reason string) error {
		if err := save("rolling-back", reason); err != nil {
			return err
		}
		if err := rollbackVerified(context.Background(), req.Plan, id, s.Handles); err != nil {
			_ = save("rollback-failed", err.Error())
			return err // systemd retries on failure
		}
		return save("rolled-back", reason+". Transaction-tagged rules removed. Observed baseline verified.")
	}
	if s.Finished() {
		return nil
	}
	switch s.Phase {
	case "pending":
	case "armed", "awaiting", "rolling-back", "rollback-failed":
		return recoverRules("Recovery service restarted or interrupted")
	default:
		return fmt.Errorf("unexpected recovery phase %q, manual review required", s.Phase)
	}
	if req.Created.IsZero() || time.Since(req.Created) > 30*time.Second || time.Since(req.Created) < 0 {
		return save("failed", "Recovery request expired before service started")
	}
	ctx := context.Background()
	inv := firewall.Collect(ctx)
	if err = preflightManaged(inv, req.Plan); err != nil {
		return save("failed", err.Error())
	}
	data, err := taggedTransaction(inv, req.Plan, id)
	if err != nil {
		return save("failed", err.Error())
	}
	existing, err := taggedRules(ctx, req.Plan, id)
	if err != nil || len(existing) != 0 {
		return save("failed", "Cannot establish unused transaction tags")
	}
	if _, err = nftCommand(ctx, data, "--check", "--json", "--file", "-"); err != nil {
		return save("failed", err.Error())
	}
	if err = preflightManaged(firewall.Collect(ctx), req.Plan); err != nil {
		return save("failed", err.Error())
	}
	if time.Since(req.Created) > 60*time.Second {
		return save("failed", "Preflight exceeded request lifetime")
	}
	if persistent {
		if err = recordBoot(id, req.Plan.Baseline); err != nil {
			return save("failed", "Cannot persist boot evidence: "+err.Error())
		}
	}
	s.Deadline = time.Now().Add(window)
	if err = save("armed", "Independent recovery armed before applying"); err != nil {
		return err
	}
	if _, err = nftCommand(ctx, data, "--json", "--file", "-"); err != nil {
		return recoverRules("Apply failed or uncertain: " + err.Error())
	}
	if s.Handles, err = verifyAndRecord(ctx, req.Plan, id, nil); err != nil {
		return recoverRules("Post-apply verification failed: " + err.Error())
	}
	if err = save("awaiting", "Test management access independently before confirming"); err != nil {
		return recoverRules("Cannot record verification")
	}
	for time.Now().Before(s.Deadline) {
		decision, err := readDecision(filepath.Join(dir, "decision"))
		if err == nil {
			if decision == "keep" && time.Now().Before(s.Deadline) {
				if _, err = verifyAndRecord(ctx, req.Plan, id, s.Handles); err != nil {
					return recoverRules("Final verification failed: " + err.Error())
				}
				if time.Now().Before(s.Deadline) {
					return save("kept", "Operator confirmed; live transaction retained (not persisted across reboot)")
				}
			}
			return recoverRules("Rollback requested or decision expired")
		}
		if !os.IsNotExist(err) {
			return recoverRules("Decision unavailable")
		}
		time.Sleep(250 * time.Millisecond)
	}
	return recoverRules("Confirmation timeout")
}

func ListRecovery() ([]RecoveryStatus, error) {
	if err := ensureRecoveryRoot(); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(recoveryRoot)
	if err != nil {
		return nil, err
	}
	if len(entries) > 1024 {
		return nil, fmt.Errorf("recovery history limit")
	}
	out := []RecoveryStatus{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		s, err := RecoveryState(e.Name())
		if err != nil {
			return out, err
		}
		out = append(out, s)
	}
	return out, nil
}
