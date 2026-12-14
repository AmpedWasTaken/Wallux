package firewall

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestManagerEvidence(t *testing.T) {
	lookup := func(s string) string { return "/usr/bin/" + s }
	data := map[string]string{
		"ufw status verbose":                        "Status: active\nDefault: deny (incoming)",
		"firewall-cmd --state":                      "running",
		"firewall-cmd --list-all-zones":             "public (active)\n  interfaces: eth0\n  ports: 443/tcp\n\ninternal\n  services: ssh",
		"firewall-cmd --permanent --list-all-zones": "internal\n  services: ssh\n\npublic\n  services: https",
	}
	collect := func() []ManagerReport {
		return managers(context.Background(), lookup, func(ctx context.Context, s string, args ...string) ([]byte, error) {
			v, ok := data[s+" "+strings.Join(args, " ")]
			if !ok {
				return nil, errors.New("permission denied")
			}
			return []byte(v), nil
		})
	}
	r := collect()
	if r[0].State != "active" || r[1].ZoneNames != "same" || len(r[1].Runtime) != 2 || !r[1].Runtime[1].Active || !strings.Contains(r[1].Runtime[1].Details, "443/tcp") {
		t.Fatal(r)
	}
	data["ufw status verbose"] = "Status: inactive"
	data["firewall-cmd --permanent --list-all-zones"] = "public\n  ports:"
	r = collect()
	if r[0].State != "inactive" || r[1].ZoneNames != "different" {
		t.Fatal(r)
	}
	delete(data, "firewall-cmd --permanent --list-all-zones")
	data["ufw status verbose"] = "unexpected"
	r = collect()
	if r[0].State != "unknown" || len(r[0].Warnings) == 0 || r[1].ZoneNames != "unknown" || len(r[1].Runtime) != 2 || len(r[1].Warnings) == 0 {
		t.Fatal(r)
	}
	for _, bad := range []string{"", "no zones", "a\n  services:\n\na\n  ports:", "a\n  ports:\nb\n  services:"} {
		if _, err := parseZones(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, r := range managers(context.Background(), func(string) string { return "" }, nil) {
		if r.State != "unknown" || len(r.Warnings) == 0 {
			t.Fatal(r)
		}
	}
}

func TestManagerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := managers(ctx, func(name string) string { return name }, func(ctx context.Context, name string, args ...string) ([]byte, error) { return nil, ctx.Err() })
	for _, r := range got {
		if r.State != "unknown" || len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], "context canceled") {
			t.Fatal(r)
		}
	}
}

func TestFirewalldZoneMarkers(t *testing.T) {
	for _, tc := range []struct {
		header          string
		active, primary bool
	}{
		{"public (default)", false, true},
		{"public (active)", true, false},
		{"public (active, default)", true, true},
		{"public (default, active)", true, true},
		{"public (default) (active)", true, true},
		{"public", false, false},
	} {
		got, err := parseZones(tc.header + "\n  target: default")
		if err != nil || len(got) != 1 || got[0].Name != "public" || got[0].Active != tc.active || got[0].Default != tc.primary {
			t.Fatal(tc, got, err)
		}
	}
	if _, err := parseZones("public (unsupported)\n  target: default"); err == nil {
		t.Fatal("unknown marker")
	}
}
