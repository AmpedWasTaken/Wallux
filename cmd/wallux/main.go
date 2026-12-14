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
		os.Exit(exitCode(e))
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
	case "recovery", "snapshot", "diff", "recovery-worker":
	default:
		if len(args) != 1 {
			return usage("unexpected arguments for %q. Run wallux help", args[0])
		}
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Print(helpText)
		return nil
	case "version":
		fmt.Println("wallux", buildVersion())
		return nil
	case "diagnostics", "capabilities":
		return printJSON(diagnostics())
	case "manage":
		if len(args) != 1 || os.Geteuid() != 0 {
			return usage("usage: sudo wallux manage (experimental)")
		}
		if err := changes.ManagementReady(); err != nil {
			return fmt.Errorf("management unavailable: %w. Use wallux for read-only inspection", err)
		}
		return tui.RunManaged(ctx)
	case "recovery":
		if len(args) == 2 && args[1] == "boot" {
			report, err := changes.InspectBoot(ctx)
			if err != nil {
				return err
			}
			return printJSON(report)
		}
		if len(args) == 2 && args[1] == "list" {
			v, e := changes.ListRecovery()
			if e != nil {
				return e
			}
			return printJSON(v)
		}
		if len(args) != 3 {
			return usage("usage: wallux recovery boot|list|status ID|keep ID|rollback ID")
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
			return usage("unknown recovery operation")
		}
	case "recovery-worker":
		if len(args) != 2 {
			return fmt.Errorf("invalid recovery worker invocation")
		}
		return changes.RunRecoveryWorker(args[1])
	case "demo":
		return tui.Run(ctx, true)
	case "managers":
		return printJSON(firewall.Managers(ctx))
	case "services":
		v := host.ReadContext(ctx)
		v.Connections = nil
		v.Warnings = append(v.Warnings, v.SocketWarnings...)
		return printJSON(v)
	case "connections":
		v := host.ReadSockets(ctx)
		return printJSON(struct {
			Namespace   string
			Connections []host.Connection
			Warnings    []string
		}{v.Namespace, v.Connections, v.SocketWarnings})
	case "traffic":
		counters, warnings := host.ReadInterfaces()
		if len(warnings) > 0 {
			return fmt.Errorf("incomplete interface data: %v", warnings)
		}
		return printJSON(counters)
	case "status":
		return printJSON(firewall.Collect(ctx))
	case "rules":
		i := firewall.Collect(ctx)
		return printJSON(struct {
			Rules             []firewall.Rule
			Sources, Warnings []string
		}{i.Rules, i.Sources, i.Warnings})
	case "audit", "doctor":
		i := firewall.Collect(ctx)
		return printJSON(struct {
			Findings          []firewall.Finding
			Sources, Warnings []string
		}{firewall.Doctor(i), i.Sources, i.Warnings})
	case "snapshot":
		if len(args) == 3 && args[1] == "inspect" {
			s, err := snapshot.Load(args[2])
			if err != nil {
				return err
			}
			return printJSON(struct {
				Integrity  string
				Restorable bool
				Snapshot   snapshot.Snapshot
			}{s.Integrity(), false, s})
		}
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
		if (len(args) != 3 && len(args) != 4) || args[1] != "create" {
			return usage("usage: wallux snapshot create FILE [LABEL] or wallux snapshot inspect|verify FILE")
		}
		i := firewall.Collect(ctx)
		if len(i.Sources) == 0 {
			return fmt.Errorf("no firewall source available; snapshot not written")
		}
		label := ""
		if len(args) == 4 {
			label = args[3]
		}
		return snapshot.SaveLabeled(args[2], i, label)
	case "diff":
		if len(args) != 3 {
			return usage("usage: wallux diff OLD NEW")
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
		return usage("unknown command %q; run wallux help", args[0])
	}
}
