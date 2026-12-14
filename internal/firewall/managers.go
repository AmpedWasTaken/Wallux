package firewall

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Manager output is independent evidence, never authority over a kernel rule.
type ManagerReport struct {
	Tool, Path, State  string
	Status             string   `json:",omitempty"`
	Runtime, Permanent []Zone   `json:",omitempty"`
	ZoneNames          string   `json:",omitempty"`
	Warnings           []string `json:",omitempty"`
}

type Zone struct {
	Name    string
	Active  bool
	Default bool
	Details string
}

func Managers(ctx context.Context) []ManagerReport {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return managers(ctx, tool, run)
}

func managers(ctx context.Context, lookup func(string) string, invoke func(context.Context, string, ...string) ([]byte, error)) []ManagerReport {
	reports := []ManagerReport{{Tool: "ufw"}, {Tool: "firewall-cmd"}}
	for n := range reports {
		r := &reports[n]
		r.Path = lookup(r.Tool)
		r.State = "unknown"
		if r.Path == "" {
			r.Warnings = []string{"utility unavailable"}
			continue
		}
		read := func(args ...string) (string, bool) {
			data, err := invoke(ctx, r.Tool, args...)
			if err != nil {
				r.Warnings = append(r.Warnings, strings.Join(args, " ")+": "+err.Error())
				return "", false
			}
			return strings.TrimSpace(string(data)), true
		}
		if r.Tool == "ufw" {
			status, ok := read("status", "verbose")
			if !ok {
				continue
			}
			r.Status = status
			line, _, _ := strings.Cut(status, "\n")
			switch strings.TrimSpace(line) {
			case "Status: active":
				r.State = "active"
			case "Status: inactive":
				r.State = "inactive"
			default:
				r.Warnings = append(r.Warnings, "unknown UFW status")
			}
			continue
		}
		state, ok := read("--state")
		if !ok {
			continue
		}
		r.Status = state
		if state != "running" {
			r.Warnings = append(r.Warnings, "firewalld did not report running")
			continue
		}
		r.State = "active"
		r.ZoneNames = "unknown"
		zones := func(args ...string) []Zone {
			raw, ok := read(args...)
			if !ok {
				return nil
			}
			z, err := parseZones(raw)
			if err != nil {
				r.Warnings = append(r.Warnings, strings.Join(args, " ")+": "+err.Error())
				return nil
			}
			return z
		}
		r.Runtime = zones("--list-all-zones")
		r.Permanent = zones("--permanent", "--list-all-zones")
		if r.Runtime != nil && r.Permanent != nil {
			r.ZoneNames = "different"
			if slices.EqualFunc(r.Runtime, r.Permanent, func(a, b Zone) bool { return a.Name == b.Name }) {
				r.ZoneNames = "same"
			}
		}
	}
	return reports
}

func parseZones(raw string) ([]Zone, error) {
	var zones []Zone
	seen := map[string]bool{}
	for _, block := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		header, details, ok := strings.Cut(block, "\n")
		name, flags, marked := strings.Cut(header, " ")
		zone := Zone{Name: name, Details: details}
		if marked {
			if !strings.HasPrefix(flags, "(") || !strings.HasSuffix(flags, ")") {
				return nil, fmt.Errorf("invalid zone header %q", header)
			}
			for _, flag := range strings.Split(strings.ReplaceAll(flags[1:len(flags)-1], ") (", ","), ",") {
				switch strings.TrimSpace(flag) {
				case "active":
					zone.Active = true
				case "default":
					zone.Default = true
				default:
					return nil, fmt.Errorf("unsupported zone marker in %q", header)
				}
			}
		}
		if !ok || name == "" || strings.ContainsAny(name, " \t:()") || seen[name] || !strings.Contains(details, ":") {
			return nil, fmt.Errorf("unrecognized or duplicate zone")
		}
		for _, line := range strings.Split(details, "\n") {
			if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				return nil, fmt.Errorf("ambiguous zone boundary")
			}
		}
		seen[name] = true
		zones = append(zones, zone)
	}
	if len(zones) == 0 {
		return nil, fmt.Errorf("empty zone report")
	}
	slices.SortFunc(zones, func(a, b Zone) int { return strings.Compare(a.Name, b.Name) })
	return zones, nil
}
