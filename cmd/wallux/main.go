package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
	"github.com/AmpedWasTaken/Wallux/internal/host"
	"github.com/AmpedWasTaken/Wallux/internal/snapshot"
	"github.com/AmpedWasTaken/Wallux/internal/tui"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if e := run(ctx, os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "wallux:", e)
		os.Exit(1)
	}
}
func printJSON(v any) error {
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	return e.Encode(v)
}
func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return tui.Run(ctx, false)
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Print("Wallux — Linux Firewall Workbench\n\n  wallux                      interactive read-only TUI\n  wallux demo                 synthetic TUI without root\n  wallux manage               experimental managed nft append (root/systemd)\n  wallux recovery list        independent transaction statuses\n  wallux recovery status ID   inspect transaction\n  wallux recovery keep ID     confirm after independent access test\n  wallux recovery rollback ID request scoped rollback\n  wallux status               firewall inventory (JSON)\n  wallux rules                rules (JSON)\n  wallux audit                evidence-based review (JSON)\n  wallux services             local sockets (JSON)\n  wallux traffic              interface counters (JSON)\n  wallux snapshot create FILE save inventory (0600)\n  wallux snapshot verify FILE check snapshot integrity\n  wallux diff OLD NEW          compare rules, order and policies\n  wallux version\n")
		return nil
	case "version":
		fmt.Println("wallux 0.1.0-dev")
		return nil
	case "manage":
		if len(args) != 1 || os.Geteuid() != 0 {
			return fmt.Errorf("usage: sudo wallux manage (experimental)")
		}
		return tui.RunManaged(ctx)
	case "recovery":
		if len(args) == 2 && args[1] == "list" {
			v, e := changes.ListRecovery()
			if e != nil {
				return e
			}
			return printJSON(v)
		}
		if len(args) != 3 {
			return fmt.Errorf("usage: wallux recovery list|status ID|keep ID|rollback ID")
		}
		switch args[1] {
		case "status":
			v, e := changes.RecoveryState(args[2])
			if e != nil {
				return e
			}
			return printJSON(v)
		case "keep", "rollback":
			return changes.RequestRecovery(args[2], args[1] == "keep")
		default:
			return fmt.Errorf("unknown recovery operation")
		}
	case "recovery-worker":
		if len(args) != 2 {
			return fmt.Errorf("invalid recovery worker invocation")
		}
		return changes.RunRecoveryWorker(args[1])
	case "demo":
		return tui.Run(ctx, true)
	case "services":
		return printJSON(host.Read())
	case "traffic":
		return printJSON(host.Read().Interfaces)
	case "status":
		return printJSON(firewall.Collect(ctx))
	case "rules":
		i := firewall.Collect(ctx)
		return printJSON(struct {
			Rules             []firewall.Rule
			Sources, Warnings []string
		}{i.Rules, i.Sources, i.Warnings})
	case "audit":
		i := firewall.Collect(ctx)
		return printJSON(struct {
			Findings          []firewall.Finding
			Sources, Warnings []string
		}{firewall.Audit(i), i.Sources, i.Warnings})
	case "snapshot":
		if len(args) == 3 && args[1] == "verify" {
			s, err := snapshot.Load(args[2])
			if err != nil {
				return err
			}
			return printJSON(struct {
				Integrity string
				Version   int
			}{s.Integrity(), s.Version})
		}
		if len(args) != 3 || args[1] != "create" {
			return fmt.Errorf("usage: wallux snapshot create|verify FILE")
		}
		i := firewall.Collect(ctx)
		if len(i.Sources) == 0 {
			return fmt.Errorf("no firewall source available; snapshot not written")
		}
		return snapshot.Save(args[2], i)
	case "diff":
		if len(args) != 3 {
			return fmt.Errorf("usage: wallux diff OLD NEW")
		}
		a, e := snapshot.Load(args[1])
		if e != nil {
			return e
		}
		b, e := snapshot.Load(args[2])
		if e != nil {
			return e
		}
		return printJSON(snapshot.Compare(a, b))
	default:
		return fmt.Errorf("unknown command %q; run wallux help", args[0])
	}
}
