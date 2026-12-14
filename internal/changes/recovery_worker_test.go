package changes

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

// Runs the actual worker state machine against the disposable nft namespace;
// no service manager or host firewall is changed by this test.
func TestRecoveryWorkerIntegration(t *testing.T) {
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" {
		t.Skip("requires disposable network namespace")
	}
	ctx := context.Background()
	for _, scenario := range []string{"timeout", "interrupted", "keep", "rollback"} {
		t.Run(scenario, func(t *testing.T) {
			inv := firewall.Collect(ctx)
			var target Target
			for _, c := range inv.Chains {
				if c.Backend == "nftables" && c.Table == "wallux" && c.Name == "input" {
					target = ChainTarget(c)
				}
			}
			p, err := Build(inv, []Operation{{Kind: "add", Target: target, Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Port: 443, Peer: "192.0.2.0/24"}}})
			if err != nil {
				t.Fatal(err)
			}
			id := "worker-" + scenario
			dir := t.TempDir()
			if err = writeRecovery(filepath.Join(dir, "request.json"), recoveryRequest{ID: id, Plan: p, Created: time.Now()}); err != nil {
				t.Fatal(err)
			}
			s := RecoveryStatus{ID: id, Phase: "pending"}
			defer func() {
				if err := rollbackTagged(ctx, p, id); err != nil {
					t.Error(err)
				}
			}()
			if scenario == "interrupted" {
				data, e := taggedTransaction(inv, p, id)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = nftCommand(ctx, data, "--json", "--file", "-"); e != nil {
					t.Fatal(e)
				}
				s.Phase = "armed"
			}
			if err = writeRecovery(filepath.Join(dir, "status.json"), s); err != nil {
				t.Fatal(err)
			}
			window := time.Second
			if scenario == "keep" || scenario == "rollback" {
				window = 15 * time.Second
				// A separate decision writer simulates the other-session CLI. Wait until
				// the worker has independently verified the applied transaction.
				done := make(chan struct{})
				defer close(done)
				go func() {
					for {
						select {
						case <-done:
							return
						case <-time.After(50 * time.Millisecond):
						}
						var current RecoveryStatus
						if readRecovery(filepath.Join(dir, "status.json"), &current) == nil && current.Phase == "awaiting" {
							_ = publishDecision(dir, scenario == "keep")
							return
						}
					}
				}()
			}
			if err = runRecoveryWorker(dir, id, window); err != nil {
				t.Fatal(err)
			}
			if err = readRecovery(filepath.Join(dir, "status.json"), &s); err != nil {
				t.Fatal(err)
			}
			if scenario == "keep" {
				if s.Phase != "kept" {
					t.Fatalf("expected kept: %+v", s)
				}
				if err = verifyTagged(ctx, p, id); err != nil {
					t.Fatal(err)
				}
			} else {
				if s.Phase != "rolled-back" {
					t.Fatalf("expected rolled-back: %+v", s)
				}
				if scenario == "timeout" && !strings.Contains(s.Message, "removed") {
					t.Fatal(s.Message)
				}
				if err = p.Check(firewall.Collect(ctx)); err != nil {
					t.Fatal("baseline not restored", err)
				}
			}
		})
	}
}

func TestPublishDecision(t *testing.T) {
	dir := t.TempDir()
	results := make(chan error, 2)
	go func() { results <- publishDecision(dir, true) }()
	go func() { results <- publishDecision(dir, false) }()
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("expected exactly one decision: %v, %v", first, second)
	}
	data, err := os.ReadFile(filepath.Join(dir, "decision"))
	if err != nil || (string(data) != "keep" && string(data) != "rollback") {
		t.Fatalf("invalid decision: %q, %v", data, err)
	}
	if publishDecision(dir, string(data) != "keep") == nil {
		t.Fatal("decision was replaced")
	}
	after, err := os.ReadFile(filepath.Join(dir, "decision"))
	if err != nil || string(after) != string(data) {
		t.Fatal("published decision changed")
	}
}

// This subprocess inherits the disposable integration network namespace.
// It intentionally does not involve the host systemd instance.
func TestRecoveryWorkerProcess(t *testing.T) {
	dir := os.Getenv("WALLUX_TEST_WORKER_DIR")
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" || dir == "" {
		t.Skip("requires disposable integration subprocess")
	}
	if err := runRecoveryWorker(dir, "worker-crash", 90*time.Second); err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryProcessRestartIntegration(t *testing.T) {
	if os.Getenv("WALLUX_NFT_INTEGRATION") != "1" {
		t.Skip("requires disposable network namespace")
	}
	ctx := context.Background()
	inv := firewall.Collect(ctx)
	var target Target
	for _, c := range inv.Chains {
		if c.Backend == "nftables" && c.Table == "wallux" && c.Name == "input" {
			target = ChainTarget(c)
		}
	}
	p, err := Build(inv, []Operation{{Kind: "add", Target: target, Spec: Spec{Action: "ACCEPT", Protocol: "tcp", Port: 443, Peer: "192.0.2.0/24"}}})
	if err != nil {
		t.Fatal(err)
	}
	const id = "worker-crash"
	dir := t.TempDir()
	defer func() {
		if err := rollbackTagged(ctx, p, id); err != nil {
			t.Error(err)
		}
	}()
	if err = writeRecovery(filepath.Join(dir, "request.json"), recoveryRequest{ID: id, Plan: p, Created: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err = writeRecovery(filepath.Join(dir, "status.json"), RecoveryStatus{ID: id, Phase: "pending"}); err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	newWorker := func() *exec.Cmd {
		cmd := exec.CommandContext(runCtx, binary, "-test.run=^TestRecoveryWorkerProcess$")
		cmd.Env = append(os.Environ(), "WALLUX_TEST_WORKER_DIR="+dir)
		return cmd
	}
	cmd := newWorker()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var state RecoveryStatus
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		if readRecovery(filepath.Join(dir, "status.json"), &state) == nil {
			if state.Phase == "awaiting" {
				break
			}
			if state.Finished() {
				t.Fatalf("unexpected worker outcome: %+v", state)
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if state.Phase != "awaiting" {
		t.Fatalf("worker never reached awaiting: %+v", state)
	}
	if err = verifyTagged(ctx, p, id); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	waited = true
	if output, err := newWorker().CombinedOutput(); err != nil {
		t.Fatalf("restart failed: %v: %s", err, output)
	}
	if err = readRecovery(filepath.Join(dir, "status.json"), &state); err != nil || state.Phase != "rolled-back" {
		t.Fatalf("restart did not recover: %+v, %v", state, err)
	}
	if err = p.Check(firewall.Collect(ctx)); err != nil {
		t.Fatal("observed baseline not restored", err)
	}
}

func TestDecisionFiles(t *testing.T) {
	d := t.TempDir()
	if err := publishDecision(d, true); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "decision")
	if got, err := readDecision(path); err != nil || got != "keep" {
		t.Fatal(got, err)
	}
	link := filepath.Join(d, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readDecision(link); err == nil {
		t.Fatal("symlink accepted")
	}
	for _, bad := range []string{"keep\n", "kee", "rollback!", "", strings.Repeat("x", 8192)} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readDecision(path); err == nil {
			t.Fatal("invalid decision accepted")
		}
	}
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readDecision(path); err == nil {
		t.Fatal("public decision accepted")
	}
}
