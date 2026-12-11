package changes

import (
	"context"
	"os"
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
							_ = os.WriteFile(filepath.Join(dir, "decision"), []byte(scenario), 0600)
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
