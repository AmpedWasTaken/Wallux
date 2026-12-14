package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/AmpedWasTaken/Wallux/internal/changes"
	"github.com/AmpedWasTaken/Wallux/internal/firewall"
)

const helpText = `Wallux · Linux firewall workbench

Usage    wallux [command]

Inspect
  (no arguments)               Start the read-only workbench
  demo                         Start a synthetic session without root
  status | rules               Inventory or rules with coverage (JSON)
  audit | doctor               Review observations and limitations (JSON)
  services | connections       Local sockets or connection records (JSON)
  traffic                      Cumulative interface counters (JSON)
  managers                     UFW status and firewalld zones (JSON)
  diagnostics | capabilities   Installed tools and scope (JSON)
  version                      Build revision

Inventory files
  snapshot create FILE [LABEL] Save a private inventory
  snapshot inspect FILE        Read observations and integrity (JSON)
  snapshot verify FILE         Check inventory checksum (JSON)
  diff OLD NEW                 Compare snapshots (JSON)

Experimental management
  manage                       Restricted nftables append with recovery
  recovery boot                Compare pending evidence after a reboot
  recovery list                Transaction states
  recovery status ID           Inspect transaction
  recovery keep ID             Confirm after independent access test
  recovery rollback ID         Request scoped rollback

Snapshots are inspection records. They cannot restore a firewall.
`

var version string

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}
		rev, dirty := "", ""
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				rev = s.Value[:min(len(s.Value), 12)]
			}
			if s.Key == "vcs.modified" && s.Value == "true" {
				dirty = "-dirty"
			}
		}
		if rev != "" {
			return rev + dirty
		}
	}
	return "unversioned (" + runtime.Version() + ")"
}

type usageError struct{ error }

func usage(format string, args ...any) error { return usageError{fmt.Errorf(format, args...)} }
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var u usageError
	if errors.As(err, &u) {
		return 2
	}
	return 1
}

type installation struct {
	Version, Platform, Go           string
	ManagementPrerequisites         string
	Tools                           map[string]string
	SocketTables, InterfaceCounters bool
	Scope                           []string
}

func diagnostics() installation {
	readable := func(path string) bool {
		f, e := os.Open(path)
		if e != nil {
			return false
		}
		f.Close()
		return true
	}
	readiness := "Installation prerequisites present. Live scope, access and recovery unverified."
	if err := changes.ManagementReady(); err != nil {
		readiness = "Unavailable: " + err.Error()
	}
	return installation{buildVersion(), runtime.GOOS + "/" + runtime.GOARCH, runtime.Version(), readiness, firewall.Tools(), readable("/proc/net/tcp"), readable("/proc/net/dev"), []string{
		"Tool paths indicate installation only. Permissions and runtime capabilities are unverified.",
		"Firewall inspection uses nftables and xtables. Use wallux managers for separate UFW and firewalld observations.",
		"Experimental management is confined to tagged native nftables appends with independent recovery.",
	}}
}
