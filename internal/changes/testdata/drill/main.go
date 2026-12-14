// The drill is excluded from normal builds. Its only operation starts a fixed
// synthetic plan in the offline test guest. The worker runs the installed CLI.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

func main() {
	cmdline, err := os.ReadFile("/proc/cmdline")
	if err != nil || !strings.Contains(" "+strings.TrimSpace(string(cmdline))+" ", " wallux.drill=1 ") {
		log.Fatal("not a drill guest")
	}
	devices, err := net.Interfaces()
	if err != nil || len(devices) != 1 || devices[0].Name != "lo" {
		log.Fatal("requires offline loopback guest")
	}
	if len(os.Args) == 3 && os.Args[1] == "recovery-worker" {
		log.Fatal(syscall.Exec("/usr/bin/wallux", os.Args, os.Environ()))
	}
	if len(os.Args) != 1 || os.Getenv("SSH_CONNECTION") == "" {
		log.Fatal("requires a guest SSH session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	inv := firewall.Collect(ctx)
	if len(inv.Warnings) != 0 {
		log.Fatal(inv.Warnings)
	}
	plan, err := changes.Build(inv, []changes.Operation{{
		Kind: "add", Target: changes.Target{Backend: "nftables", Family: "inet", Table: "wallux", Chain: "input"},
		Spec: changes.Spec{Action: "ACCEPT", Protocol: "tcp", Peer: "192.0.2.0/24", Port: 443},
	}})
	if err != nil {
		log.Fatal(err)
	}
	id, err := changes.StartRecovery(ctx, plan)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id)
	// The guest supervisor disconnects the initiating SSH client while this
	// process still owns the terminal. It never submits a keep decision.
	time.Sleep(3 * time.Minute)
}
